# SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
# SPDX-License-Identifier: Apache-2.0
"""Offline checks of the runner's OpenRouter configuration."""
import os
import subprocess
import tempfile
import unittest
from pathlib import Path
from unittest import mock

import failure_analysis as fa

HELPER = Path(__file__).resolve().parents[1] / "osworld_openrouter.sh"


class OpenRouterTests(unittest.TestCase):
    def run_helper(self, script, **env):
        with tempfile.TemporaryDirectory() as home:
            folder = Path(home) / "osworld"
            folder.mkdir()
            (folder / "openrouter-secret-id").write_text("test-id\n")
            return subprocess.run(
                ["bash", "-eu", "-c", 'source "$1"\n' + script, "test", str(HELPER)],
                env={"HOME": home, "PATH": os.defpath, **env}, capture_output=True, text=True,
            )

    def test_benchmark_profiles(self):
        for version in ("2.1", "1.0"):
            with self.subTest(benchmark=version):
                result = self.run_helper("""
                    configure_osworld_models
                    echo "$OSWORLD_AGENT_MODEL $OSWORLD_OPENROUTER_AGENT $OSWORLD_OPENROUTER_VISION_EFFORT"
                    echo "${OSWORLD_OPENROUTER_JUDGE:-none} ${OSWORLD_OPENROUTER_SIMULATOR:-none}"
                """, BENCHMARK=version, OSWORLD_OPENROUTER_JUDGE="stale")
                self.assertEqual(result.returncode, 0, result.stderr)
                models = "openai/gpt-6.2-sol openai/gpt-6.1-terra" if version == "2.1" else "none none"
                self.assertEqual(result.stdout.splitlines(), ["astra-openrouter openai/gpt-6.2-astra minimal", models])

    def test_secret_lookup_and_mask(self):
        result = self.run_helper("""
            aws() {
                [[ "$*" == "secretsmanager get-secret-value --region us-east-1 --secret-id test-id --query SecretString --output text" ]] || return 1
                echo sk-or-test
            }
            load_openrouter_key
            bash -c '[[ $OPENROUTER_API_KEY == sk-or-test ]]'
        """, GITHUB_ACTIONS="true")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stdout, "::add-mask::sk-or-test\n")
        self.assertEqual(result.stderr, "")

    def test_missing_and_invalid_secret_clear_inherited_key(self):
        for stub in ("return 1", "echo None", "echo invalid", "echo sk-or-test; echo invalid"):
            result = self.run_helper("aws() { " + stub + "; }\n" + """
                if load_openrouter_key; then exit 1; fi
                [[ -z ${OPENROUTER_API_KEY:-} ]]
            """, OPENROUTER_API_KEY="stale", NVIDIA_API_KEY="unused")
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertEqual(result.stdout + result.stderr, "")

    def test_analysis_requires_openrouter_key_and_uses_fixed_endpoint(self):
        with mock.patch.dict(os.environ, {"NVIDIA_API_KEY": "unused", "REPORT_MODEL_BASE_URL": "https://invalid"},
                             clear=True):
            self.assertIsNone(fa.gateway_from_env())
            os.environ["OPENROUTER_API_KEY"] = "test"
            gateway = fa.gateway_from_env()
            self.assertEqual(gateway.url, "https://openrouter.ai/api/v1/chat/completions")
            self.assertEqual((gateway.model, gateway.effort, gateway.api_key), ("openai/gpt-6.2-astra", "high", "test"))
