"""Makes the packages as they would be published, each with the AnyOwl that it brings along. Nothing is published here.

    sh pack/build.sh 0.1.0 && python clients/pack.py 0.1.0

dist/npm holds one package for each system, which npm installs only there, and the package itself; dist/pypi one wheel for each system.
"""

import base64
import hashlib
import json
import os
import re
import shutil
import subprocess
import sys
import tarfile
import zipfile
from pathlib import Path

root = Path(__file__).parents[1]
dist = root / "dist"
version = sys.argv[1]
NAME = re.search(r'^\tName *= "(.*)"$', (root / "internal/keep/keep.go").read_text(), re.M)[1]
# What build.sh, npm and pip call the same system.
systems = {
    "linux-amd64": ("linux-x64", "manylinux2014_x86_64.musllinux_1_1_x86_64"),
    "linux-arm64": ("linux-arm64", "manylinux2014_aarch64.musllinux_1_1_aarch64"),
    "darwin-amd64": ("darwin-x64", "macosx_11_0_x86_64"),
    "darwin-arm64": ("darwin-arm64", "macosx_11_0_arm64"),
    "windows-amd64": ("win32-x64", "win_amd64"),
    "windows-arm64": ("win32-arm64", "win_arm64"),
}


def programs(system: str) -> dict[str, bytes]:
    """The programs in what build.sh made for a system."""
    at = dist / f"{NAME}-{system}"
    if system.startswith("windows"):
        with zipfile.ZipFile(f"{at}.zip") as z:
            return {n: z.read(n) for n in z.namelist() if n.endswith(".exe")}
    with tarfile.open(f"{at}.tar.gz") as t:
        return {NAME: t.extractfile(NAME).read()}


def npm(found: dict[str, dict[str, bytes]]) -> None:
    out = dist / "npm"
    shutil.rmtree(out, ignore_errors=True)
    out.mkdir()
    made = []
    for system, files in found.items():
        name = systems[system][0]
        at = out / name
        at.mkdir()
        for n, b in files.items():
            (at / n).write_bytes(b)
            (at / n).chmod(0o755)
        shutil.copy(root / "LICENSE", at)
        platform, arch = name.split("-")
        (at / "package.json").write_text(json.dumps({
            "name": f"@{NAME}/{name}", "version": version, "description": f"{NAME} for {name}", "license": "Apache-2.0",
            "repository": "github:limulidae/AnyOwl", "os": [platform], "cpu": [arch], "files": sorted(files),
        }, indent=2))
        made.append(f"@{NAME}/{name}")
        subprocess.run(["npm", "pack", "--silent", "--pack-destination", str(out)], cwd=at, check=True, shell=os.name == "nt")
        shutil.rmtree(at)
    at = out / "js"
    shutil.copytree(root / "clients/js", at, ignore=shutil.ignore_patterns("node_modules", "test"))
    p = json.loads((at / "package.json").read_text())
    p["version"], p["optionalDependencies"] = version, {n: version for n in made}
    (at / "package.json").write_text(json.dumps(p, indent=2))
    subprocess.run(["npm", "pack", "--silent", "--pack-destination", str(out)], cwd=at, check=True, shell=os.name == "nt")
    shutil.rmtree(at)


def wheels(found: dict[str, dict[str, bytes]]) -> None:
    out = dist / "pypi"
    shutil.rmtree(out, ignore_errors=True)
    out.mkdir()
    at = root / "clients/python"
    name = NAME.replace("-", "_")
    toml = (at / "pyproject.toml").read_text()
    about = re.search(r'^description = "(.*)"$', toml, re.M)[1]
    python = re.search(r'^requires-python = "(.*)"$', toml, re.M)[1]
    for system, files in found.items():
        tags = systems[system][1].split(".")
        info = f"{name}-{version}.dist-info"
        inside = {f"{name}/{f.name}": f.read_bytes() for f in sorted((at / "anyowl").glob("*")) if f.suffix in (".py", ".typed")}
        inside |= {f"{name}/bin/{n}": b for n, b in files.items()}
        inside[f"{info}/METADATA"] = (f"Metadata-Version: 2.4\nName: {NAME}\nVersion: {version}\nSummary: {about}\nRequires-Python: {python}\n"
                                      f"License-Expression: Apache-2.0\nDescription-Content-Type: text/markdown\n\n{(at / 'README.md').read_text('utf-8')}").encode()
        inside[f"{info}/WHEEL"] = ("Wheel-Version: 1.0\nGenerator: pack.py\nRoot-Is-Purelib: false\n" + "".join(f"Tag: py3-none-{t}\n" for t in tags)).encode()
        inside[f"{info}/licenses/LICENSE"] = (root / "LICENSE").read_bytes()
        record = "".join(f"{n},sha256={base64.urlsafe_b64encode(hashlib.sha256(b).digest()).decode().rstrip('=')},{len(b)}\n" for n, b in inside.items())
        inside[f"{info}/RECORD"] = (record + f"{info}/RECORD,,\n").encode()
        with zipfile.ZipFile(out / f"{name}-{version}-py3-none-{'.'.join(tags)}.whl", "w", zipfile.ZIP_DEFLATED) as z:
            for n, b in inside.items():
                i = zipfile.ZipInfo(n, (2026, 1, 1, 0, 0, 0))
                i.external_attr = (0o100755 if "/bin/" in n else 0o100644) << 16
                i.compress_type = zipfile.ZIP_DEFLATED
                z.writestr(i, b)


found = {s: programs(s) for s in systems if list(dist.glob(f"{NAME}-{s}.*"))}
npm(found)
wheels(found)
for f in sorted([*(dist / "npm").iterdir(), *(dist / "pypi").iterdir()]):
    print(f"{f.stat().st_size / 1e6:6.1f} MB  {f.relative_to(root)}")
