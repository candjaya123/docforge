"""Build a checksummed Windows x64 DocForge preview package."""
import argparse, hashlib, json, os, shutil, subprocess, sys, zipfile
from pathlib import Path

ROOT=Path(__file__).resolve().parents[1]
def run(args,cwd):
    result=subprocess.run(args,cwd=cwd,text=True,capture_output=True)
    if result.returncode:
        raise RuntimeError(f"{' '.join(map(str,args))} failed: {result.stderr or result.stdout}")
    return result.stdout.strip()
def build(output,version):
    output=Path(output).resolve()
    npm="npm.cmd" if os.name=="nt" else "npm"
    if output.exists() and any(output.iterdir()): raise ValueError(f"output directory must be empty: {output}")
    run([npm,"run","typecheck"],ROOT/"web")
    run([npm,"run","test"],ROOT/"web")
    run([npm,"run","build"],ROOT/"web")
    run([sys.executable,"-m","unittest","discover","-s","tests/install","-p","test_*.py"],ROOT)
    run(["go","test","./..."],ROOT)
    run(["go","vet","./..."],ROOT)
    output.mkdir(parents=True,exist_ok=True)
    binary=output/"docforge.exe"
    run(["go","build","-trimpath","-buildvcs=false","-ldflags",f"-s -w -X docforge/internal/cli.Version={version}","-o",str(binary),"./cmd/docforge"],ROOT)
    shutil.copy2(ROOT/"docs"/"product-package-README.md",output/"README.md")
    shutil.copy2(ROOT/"docs"/"product-preview.md",output/"RELEASE-NOTES.md")
    shutil.copy2(ROOT/"docs"/"acceptance-results.md",output/"acceptance-results.md")
    shutil.copy2(ROOT/"scripts"/"Install-DocForge.ps1",output/"Install-DocForge.ps1")
    shutil.copy2(ROOT/"scripts"/"Uninstall-DocForge.ps1",output/"Uninstall-DocForge.ps1")
    run([sys.executable,"scripts/build-third-party-notices.py","--output",str(output/"THIRD-PARTY-NOTICES.txt")],ROOT)
    shutil.copytree(ROOT/"skills"/"docforge",output/"docforge")
    archive=output/"docforge-windows-amd64.zip"
    with zipfile.ZipFile(archive,"w",zipfile.ZIP_DEFLATED) as z:
        for path in sorted(output.iterdir()):
            if path==archive: continue
            if path.is_file(): z.write(path,path.name)
            else:
                for f in sorted(path.rglob("*")):
                    if f.is_file(): z.write(f,f.relative_to(output).as_posix())
    digest=hashlib.sha256(archive.read_bytes()).hexdigest()
    (output/"SHA256SUMS.txt").write_text(f"{digest}  {archive.name}\n",encoding="ascii")
    with zipfile.ZipFile(archive) as z:
        for name in z.namelist():
            if name.endswith(".env") or "node_modules/" in name: raise ValueError(f"unexpected sensitive/build path: {name}")
    return digest

def main():
    p=argparse.ArgumentParser();p.add_argument("--output",required=True);p.add_argument("--version",default="0.2.0-preview");a=p.parse_args()
    try: print(build(a.output,a.version))
    except (OSError,ValueError,RuntimeError) as e: print(f"release failed: {e}",file=sys.stderr);return 1
    return 0
if __name__=="__main__": raise SystemExit(main())
