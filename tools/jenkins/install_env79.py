"""Install the checked launcher and print the rendered env79 Groovy fragment."""
import hashlib
from pathlib import Path

from env79_source import HOME, digest, require


def render(source, launchers):
    launcher = source/'env79_source.py'
    sha = digest(launcher)
    launchers.mkdir(mode=0o700, parents=True, exist_ok=True)
    installed = launchers/(sha+'.py')
    if not installed.exists():
        with installed.open('xb') as f:
            f.write(launcher.read_bytes())
        installed.chmod(0o500)
    require(digest(installed) == sha, 'installed launcher checksum mismatch')
    template = (source/'env79.groovy').read_text().replace('@LAUNCHER_SHA@', sha)
    return template.replace('@PIPELINE_VERSION@', hashlib.sha256(template.encode()).hexdigest())


if __name__ == '__main__':
    print(render(Path(__file__).resolve().parent, HOME/'launchers'), end='')
