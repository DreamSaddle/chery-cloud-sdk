#!/usr/bin/env python3
"""Keep the six standalone QQ login fixture copies identical."""
from pathlib import Path
import argparse

ROOT = Path(__file__).resolve().parents[1]
TARGETS = [
    'python/tests/qq_login_vectors.json', 'go/testdata/qq_login_vectors.json',
    'php/tests/qq_login_vectors.json', 'apple/Tests/CheryVehicleSDKTests/qq_login_vectors.json',
    'android/src/test/resources/qq_login_vectors.json', 'harmony/tests/qq_login_vectors.json',
]
parser = argparse.ArgumentParser()
parser.add_argument('--check', action='store_true')
args = parser.parse_args()
source = (ROOT / 'protocol/qq_login_vectors.json').read_bytes()
for name in TARGETS:
    path = ROOT / name
    if args.check:
        if not path.is_file() or path.read_bytes() != source:
            raise SystemExit('Fixture differs: ' + name)
    else:
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_bytes(source)
print('Checked six QQ fixtures' if args.check else 'Updated six QQ fixtures')
