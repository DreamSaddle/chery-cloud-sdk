#!/usr/bin/env python3
"""Keep standalone language test fixtures identical to the reviewed energy vectors."""
from pathlib import Path
import argparse
ROOT = Path(__file__).resolve().parents[1]
TARGETS = [
    'python/tests/energy_vectors.json', 'go/testdata/energy_vectors.json',
    'php/tests/energy_vectors.json', 'apple/Tests/CheryVehicleSDKTests/energy_vectors.json',
    'android/src/test/resources/energy_vectors.json', 'harmony/tests/energy_vectors.json',
]
parser = argparse.ArgumentParser()
parser.add_argument('--check', action='store_true')
args = parser.parse_args()
source = (ROOT / 'protocol/energy_vectors.json').read_bytes()
for name in TARGETS:
    p = ROOT / name
    if args.check:
        if not p.is_file() or p.read_bytes() != source:
            raise SystemExit('Fixture differs: ' + name)
    else:
        p.parent.mkdir(parents=True, exist_ok=True)
        p.write_bytes(source)
print('Checked six energy fixtures' if args.check else 'Updated six energy fixtures')
