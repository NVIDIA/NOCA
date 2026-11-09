# SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
# SPDX-License-Identifier: Apache-2.0

"""Release policy and command ordering checks; no registry writes required."""

import importlib.util
import json
import os
from pathlib import Path
import subprocess
import tempfile
import unittest
from unittest.mock import patch


SCRIPT = Path(__file__).resolve().parents[1] / "scripts/release-image.py"


@unittest.skipUnless(SCRIPT.is_file(), "source-checkout release tool tests")
class ImageReleaseTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        spec = importlib.util.spec_from_file_location("image_release", SCRIPT)
        cls.release = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(cls.release)

    def setUp(self):
        temporary = tempfile.TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        self.root = Path(temporary.name)
        self.records = self.root / "records"
        self.records.mkdir()
        self.revision = "a" * 40
        self.digests = {"amd64": "sha256:" + "1" * 64, "arm64": "sha256:" + "2" * 64}
        self.index_digest = "sha256:" + "3" * 64
        self.calls = []
        self.index = {"schemaVersion": 2, "manifests": [
            {"digest": digest, "platform": {"os": "linux", "architecture": arch}}
            for arch, digest in self.digests.items()
        ]}
        self.write_records("v1.2.3")
        environment = dict(COSIGN_PRIVATE_KEY="test-key", COSIGN_PASSWORD="test-password",
                           GITHUB_RUN_ID="123", GITHUB_RUN_ATTEMPT="2")
        self.environment = patch.dict(os.environ, environment)
        self.environment.start()
        self.addCleanup(self.environment.stop)

    def write_records(self, tag):
        for arch, digest in self.digests.items():
            (self.records / (arch + ".json")).write_text(json.dumps(dict(
                repository=self.release.REPOSITORY, architecture=arch, digest=digest,
                revision=self.revision, tag=tag)), encoding="utf-8")

    def fake_run(self, *args, capture=False, env=None):
        self.calls.append(args)
        if args[:2] == ("cosign", "public-key"):
            return self.release.PUBLIC_KEY.read_text(encoding="utf-8")
        if args[:2] in (("cosign", "sign"), ("cosign", "verify")):
            self.assertEqual(env["COSIGN_REPOSITORY"], self.release.REPOSITORY + "/signatures")
        if args[:4] == ("docker", "buildx", "imagetools", "inspect"):
            return json.dumps(self.index) if "--raw" in args else self.index_digest + "\n"
        return None

    def publish(self, tag="v1.2.3", latest=False):
        self.release.publish(self.records, tag, self.revision, latest, self.root / "agent-image.json")

    def promotions(self):
        return [args for args in self.calls if args[:4] == ("docker", "buildx", "imagetools", "create")
                and self.release.REPOSITORY + ":v1.2.3" in args]

    def test_both_native_images_and_index_are_verified_before_tags_are_promoted(self):
        with patch.object(self.release, "run", self.fake_run):
            self.publish(latest=True)
        verified = [args[-1] for args in self.calls if args[:2] == ("cosign", "verify")]
        expected = [self.release.REPOSITORY + "@" + d for d in (*self.digests.values(), self.index_digest)]
        self.assertEqual(verified, expected)
        promotion, = self.promotions()
        self.assertIn(self.release.REPOSITORY + ":latest", promotion)
        self.assertLess(max(i for i, args in enumerate(self.calls) if args[:2] == ("cosign", "verify")),
                        self.calls.index(promotion))
        metadata = json.loads((self.root / "agent-image.json").read_text())
        self.assertEqual(metadata["digest"], self.index_digest)
        self.assertEqual(metadata["platforms"], self.digests)
        self.assertNotIn("test-key", json.dumps(self.calls))

    def test_failed_signature_verification_prevents_tag_promotion(self):
        def fail_verify(*args, **kwargs):
            if args[:2] == ("cosign", "verify"):
                raise subprocess.CalledProcessError(1, args)
            return self.fake_run(*args, **kwargs)
        with patch.object(self.release, "run", fail_verify), self.assertRaises(subprocess.CalledProcessError):
            self.publish()
        self.assertFalse(self.promotions())
        self.assertFalse((self.root / "agent-image.json").exists())

    def test_wrong_key_and_wrong_index_prevent_tag_promotion(self):
        with patch.object(self.release, "run", return_value="wrong-public-key"), self.assertRaisesRegex(ValueError, "trusted public key"):
            self.publish()
        self.index["manifests"][0]["digest"] = "sha256:" + "4" * 64
        with patch.object(self.release, "run", self.fake_run), self.assertRaisesRegex(ValueError, "tested native"):
            self.publish()
        self.assertFalse(self.promotions())

    def test_missing_or_mismatched_native_record_prevents_registry_operations(self):
        with patch.object(self.release, "run", side_effect=AssertionError("registry operation")):
            with self.assertRaises(ValueError):
                self.release.read_digests(self.records, "v1.2.4", self.revision)
            (self.records / "arm64.json").unlink()
            with self.assertRaises(ValueError):
                self.publish()

    def test_development_release_never_updates_latest(self):
        tag = "v1.2.3-dev-v4"
        self.write_records(tag)
        with patch.object(self.release, "run", self.fake_run):
            self.publish(tag=tag)
        self.assertFalse(any(self.release.REPOSITORY + ":latest" in args for args in self.calls))
        with patch.object(self.release, "run", side_effect=AssertionError("registry operation")), self.assertRaises(ValueError):
            self.publish(tag=tag, latest=True)

    def test_missing_key_or_password_stops_publication(self):
        for name in ("COSIGN_PRIVATE_KEY", "COSIGN_PASSWORD"):
            with self.subTest(name=name), patch.dict(os.environ, {name: ""}), \
                    patch.object(self.release, "run", side_effect=AssertionError("registry operation")), \
                    self.assertRaisesRegex(ValueError, name):
                self.publish()

    def test_record_checks_the_actual_pushed_architecture_and_source_labels(self):
        image = dict(Os="linux", Architecture="amd64", Config={"Labels": {
            "org.opencontainers.image.revision": self.revision, "org.opencontainers.image.version": "v1.2.3"}},
            RepoDigests=[self.release.REPOSITORY + "@" + self.digests["amd64"]])
        output = self.root / "record.json"
        with patch.object(self.release, "run", return_value=json.dumps([image])):
            self.release.record_image("candidate", "amd64", "v1.2.3", self.revision, output)
            with self.assertRaises(ValueError):
                self.release.record_image("candidate", "arm64", "v1.2.3", self.revision, output)
            with self.assertRaises(ValueError):
                self.release.record_image("candidate", "amd64", "v1.2.4", self.revision, output)
        self.assertEqual(json.loads(output.read_text())["digest"], self.digests["amd64"])

    def test_index_rejects_missing_and_duplicate_platforms(self):
        self.index["manifests"][1]["platform"]["architecture"] = "amd64"
        with self.assertRaises(ValueError):
            self.release.validate_index(self.index, self.digests)
        self.index["manifests"].pop()
        with self.assertRaises(ValueError):
            self.release.validate_index(self.index, self.digests)
