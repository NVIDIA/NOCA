---
name: python-env-setup
description: >-
  Creating and repairing Python environments (conda, venv, pip) for an existing project whose
  requirements file, README or setup.py may be missing, outdated or wrong: working out the real
  dependency set, choosing compatible versions (PyTorch, numpy<2 for older
  code and similar), working around channel, build and disk-space problems, and verifying
  imports.
kind: execution
profiles: [terminal_use]
---
## Working out the dependencies
- Collect all evidence: requirements*.txt, setup.py/setup.cfg/pyproject.toml, environment.yml,
  Dockerfile, CI configs, README, and the imports in .py files and notebooks:
  `grep -rhoE "^\s*(import|from)\s+[A-Za-z_][A-Za-z0-9_]*" --include=*.py . | awk '{print $2}' | sort -u`
  (for .ipynb, grep the JSON). Also check config files that name classes or modules, and
  optional imports inside functions.
- Map import names to pip names (cv2→opencv-python, PIL→pillow, yaml→pyyaml,
  sklearn→scikit-learn, skimage→scikit-image). Exclude the project's own
  packages and the standard library.
- If the project is a renamed copy or fork of a known project (same module layout, licence,
  citation, URLs, class names), use the upstream project's published requirements for the
  matching version as the baseline. They often include runtime packages that never appear as
  imports.
- Old code needs old pins: numpy<2, matching versions of simulation or ML frameworks,
  protobuf, and setuptools for legacy builds. Use release dates and removed-API errors
  (ImportError on a class) to choose versions.

## PyTorch
- torch companion packages (torchvision, torchaudio, ...) must match the torch version; take the
  matching set from pytorch.org's version table and install from the same index. Without a GPU use
  `--index-url https://download.pytorch.org/whl/cpu`.
- Install torch first, then the rest with torch pinned, so pip does not swap in another torch.

## Conda
- Load conda in non-interactive shells: `source ~/miniconda3/etc/profile.d/conda.sh` (or
  `~/anaconda3/...`). Create with `conda create -y -n NAME python=3.X`. Run inside it with
  `conda run -n NAME ...` or the env's own `bin/python -m pip`.
- If the default channels fail with a Terms of Service error, use
  `-c conda-forge --override-channels`. Don't accept the ToS on the user's behalf without asking.
- Editable install of the project: `pip install -e .`. If packages lack `__init__.py` and the
  import fails, use `pip install -e . --config-settings editable_mode=compat`.
- Build failures: install the missing build tool (cmake<4, a compiler via conda, or
  `python3-dev`). Read the first error in the log, not the last line.

## Disk and safety
- Check `df -h` before large installs. Free space with `pip cache purge`,
  `conda clean -a -y` and `--no-cache-dir`. Never delete files you didn't create, even large
  ones in /tmp or the repo, and don't edit the user's requirements files unless asked. Write
  your own corrected list to a new file.

## Verification
- In the target env, import every dependency and the project's packages in one script,
  printing OK/FAIL per module (`importlib.import_module`), and run `python -m pip check`.
- Confirm the env works the way the user will use it: a new login shell, `conda activate NAME`,
  `python -c "import <project>"`, and the project's smallest test or entry point if it is cheap.
- Report the final package list with versions and any package left out on purpose.
