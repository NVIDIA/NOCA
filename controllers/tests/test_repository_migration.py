# SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
# SPDX-License-Identifier: Apache-2.0

"""Check monorepo source setup paths and delivered attribution."""

from email.message import Message
import csv
import hashlib
import json
from pathlib import Path
import shutil
import tempfile
from types import SimpleNamespace
import unittest
from unittest.mock import patch

import linux_ssh_setup
import windows_ssh_setup
from scripts import stage_package

ROOT = Path(__file__).resolve().parents[1]


class RepositoryLayoutTests(unittest.TestCase):
    def setup_instance(self, module, name, config):
        cls = getattr(module, name)
        with patch.object(module, "load_env_config", return_value=(config, "test-config")), \
                patch.object(cls, "_setup_logging"):
            return cls("example.invalid", "test-user", "test-password")

    def test_monorepo_setup_runs_in_controllers_but_clones_the_repository_root(self):
        for module, name, checkout, service_dir in (
            (linux_ssh_setup, "LinuxSSHSetup", "/opt/NOCA", "/opt/NOCA/controllers"),
            (windows_ssh_setup, "WindowsSSHSetup", "C:\\NOCA", "C:\\NOCA\\controllers"),
        ):
            with self.subTest(platform=name):
                instance = self.setup_instance(module, name, {"TARGET_DIR": checkout})
                self.assertEqual(instance.checkout_dir, checkout)
                self.assertEqual(instance.target_dir, service_dir)
                self.assertEqual(instance.repo_url, "github.com/NVIDIA/NOCA.git")

    def test_standalone_layout_remains_available(self):
        instance = self.setup_instance(linux_ssh_setup, "LinuxSSHSetup",
                                       {"TARGET_DIR": "/opt/services", "REPO_SUBDIR": ""})
        self.assertEqual(instance.checkout_dir, instance.target_dir)

    def test_setup_subdirectory_cannot_escape_the_checkout(self):
        for module, name in ((linux_ssh_setup, "LinuxSSHSetup"), (windows_ssh_setup, "WindowsSSHSetup")):
            with self.subTest(platform=name), self.assertRaises(ValueError):
                self.setup_instance(module, name, {"REPO_SUBDIR": "../other"})


class PackageNoticeTests(unittest.TestCase):
    def test_notices_use_utf8_with_a_legacy_windows_default_encoding(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            relative = Path('example.dist-info/licenses/LICENSE.日本語')
            source = root / relative
            source.parent.mkdir(parents=True)
            original = 'Copyright 示例 Author\nMIT license fixture\n'.encode('utf-8') + b'Legacy byte: \xff\n'
            source.write_bytes(original)
            cached_bytecode = relative.parent / "__pycache__" / "notice.cpython-311.pyc"
            cache = root / cached_bytecode
            cache.parent.mkdir()
            cache.write_bytes(b"synthetic bytecode")
            metadata = Message()
            metadata['Name'] = 'example'
            metadata['License-Expression'] = 'MIT'
            distribution = SimpleNamespace(metadata=metadata, version='1.0', files=[relative, cached_bytecode],
                                            locate_file=lambda item: root / item)
            output = root / 'output'
            output.mkdir()
            original_open = Path.open

            def legacy_open(path, mode='r', buffering=-1, encoding=None, errors=None, newline=None):
                if 'b' not in mode and encoding in (None, 'locale'):
                    encoding = 'cp1252'
                return original_open(path, mode, buffering, encoding, errors, newline)

            with patch.object(stage_package.importlib.metadata, 'distributions', return_value=[distribution, distribution]), \
                    patch.object(Path, 'open', legacy_open):
                stage_package.collect_notices(output)
            retained = output / 'third_party/licenses/example@1.0' / relative
            self.assertEqual(retained.read_bytes(), original)
            self.assertIn('Copyright 示例 Author', (output / 'THIRD-PARTY.txt').read_text(encoding='utf-8'))
            self.assertIn('Legacy byte: \ufffd', (output / 'THIRD-PARTY.txt').read_text(encoding='utf-8'))
            self.assertIn(relative.name, (output / 'third_party/SUMMARY.csv').read_text(encoding='utf-8'))
            records = json.loads((output / 'third_party/LICENSE_SOURCES.json').read_text(encoding='utf-8'))
            self.assertEqual(records, [{
                "package": "example",
                "version": "1.0",
                "path": str(retained.relative_to(output)),
                "sha256": hashlib.sha256(original).hexdigest(),
            }])
            self.assertFalse((output / "third_party/licenses/example@1.0" / cached_bytecode).exists())
            self.assertEqual((output / "THIRD-PARTY.txt").read_text(encoding="utf-8").count("Copyright 示例 Author"), 1)

    def test_staging_preserves_the_upstream_notice_and_records_its_location(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            (root / "dist").mkdir()
            for name in stage_package.BINARIES:
                (root / "dist" / name).write_bytes(b"synthetic binary for staging only")
            for name in (*stage_package.HELPERS["linux"], "LICENSE", "NOTICE", "THIRD_PARTY_NOTICES.md"):
                path = root / name
                path.parent.mkdir(parents=True, exist_ok=True)
                path.write_text("fixture\n")
            shutil.copyfile(ROOT / "service-transport.json", root / "service-transport.json")
            shutil.copyfile(ROOT / "credential-contract.json", root / "credential-contract.json")
            (root / "scripts").mkdir()
            shutil.copyfile(ROOT / "scripts/verify_service_artifacts.py", root / "scripts/verify_service_artifacts.py")
            relative = Path("example.dist-info/licenses/LICENSE")
            notice = root / relative
            notice.parent.mkdir(parents=True)
            notice.write_text("Copyright Example Author\nMIT license fixture\n")
            metadata = Message()
            metadata["Name"] = "example"
            metadata["License-Expression"] = "MIT"
            distribution = SimpleNamespace(metadata=metadata, version="1.0", files=[relative],
                                            locate_file=lambda item: root / item)
            output = root / "artifacts-linux"
            with patch.object(stage_package, "ROOT", root), \
                    patch.object(stage_package.importlib.metadata, "distributions", return_value=[distribution]):
                stage_package.stage("linux", output)
            self.assertEqual(json.loads((output / "credential-contract.json").read_text()), {
                "version": 1, "token_format": "sha256-v1", "runtime_tls": True,
            })
            delivered = output / "third_party/licenses/example@1.0" / relative
            self.assertEqual(delivered.read_bytes(), notice.read_bytes())
            self.assertIn("Copyright Example Author", (output / "THIRD-PARTY.txt").read_text())
            summary = (output / "third_party/SUMMARY.csv").read_text()
            self.assertIn("example,1.0,MIT", summary)
            self.assertIn(str(delivered.relative_to(output)), summary)
            self.assertTrue((output / "LICENSE").is_file())

    def test_windows_staging_records_verified_supplemental_notices(self):
        packages = {
            "MouseInfo": ("0.1.3", "GPL-3.0-or-later"),
            "PyGetWindow": ("0.0.9", "BSD-3-Clause"),
            "PyMsgBox": ("2.0.1", "Review required"),
        }
        distributions = []
        for name, (version, _) in packages.items():
            metadata = Message()
            metadata["Name"] = name
            distributions.append(SimpleNamespace(metadata=metadata, version=version, files=[]))
        with tempfile.TemporaryDirectory() as temporary:
            output = Path(temporary)
            with patch.object(stage_package.importlib.metadata, "distributions", return_value=distributions):
                stage_package.collect_notices(output, "windows")
            with (output / "third_party/SUMMARY.csv").open(encoding="utf-8", newline="") as stream:
                summary = {row["Package"]: row for row in csv.DictReader(stream)}
            for name, (_, declaration) in packages.items():
                self.assertTrue(summary[name]["LicenseDeclaration"].startswith(declaration))
            self.assertEqual(summary["liblzma"]["LicenseDeclaration"], "0BSD")
            sources = json.loads((output / "third_party/LICENSE_SOURCES.json").read_text(encoding="utf-8"))
            self.assertEqual({item["package"] for item in sources}, {"MouseInfo", "PyGetWindow", "liblzma"})
            for item in sources:
                staged = (output / item["path"]).read_bytes()
                self.assertEqual(staged, (ROOT.parent / item["path"]).read_bytes())
                self.assertEqual(hashlib.sha256(staged).hexdigest(), item["sha256"])


if __name__ == "__main__":
    unittest.main()
