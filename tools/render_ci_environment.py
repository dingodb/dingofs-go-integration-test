#!/usr/bin/env python3
"""Render the 40-dingofs-DingoStore CI template using an existing dedicated filesystem and work root."""
import argparse
import os
from pathlib import Path
import re
import yaml

ROOT = Path(__file__).resolve().parents[1]

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--filesystem', required=True, help='existing dedicated CI filesystem')
    parser.add_argument('--work-root', required=True, type=Path, help='absolute dedicated work directory')
    parser.add_argument('--output', required=True, type=Path, help='new environment YAML file')
    args = parser.parse_args()
    if not re.fullmatch(r'[A-Za-z0-9][A-Za-z0-9_.-]*', args.filesystem):
        parser.error('filesystem must be a concrete name, not a placeholder')
    if not args.work_root.is_absolute() or args.work_root == Path('/') or '..' in args.work_root.parts:
        parser.error('work-root must be an absolute dedicated directory without ..')
    doc = yaml.safe_load((ROOT/'configs/ci/environment.template.yaml').read_text())
    doc['environment']['filesystem']['name'] = args.filesystem
    doc['environment']['clients']['settings']['work_root'] = str(args.work_root/'client')
    doc['environment']['remote_cache']['isolated_pools']['lifecycle-tests']['nodes']['slot1']['work_root'] = str(args.work_root/'cache-slot1')
    try:
        fd = os.open(args.output, os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600)
    except OSError as exc:
        parser.error(str(exc))
    with os.fdopen(fd, 'w') as output:
        yaml.safe_dump(doc, output, sort_keys=False)
    print(args.output)

if __name__ == '__main__':
    main()
