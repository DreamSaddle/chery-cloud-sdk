#!/usr/bin/env python3
"""Keep standalone language test fixtures identical to the reviewed capability vectors."""
from pathlib import Path
import argparse
ROOT = Path(__file__).resolve().parents[1]
TARGETS = [
    'python/tests/vehicle_capability_vectors.json', 'go/testdata/vehicle_capability_vectors.json',
    'php/tests/vehicle_capability_vectors.json', 'apple/Tests/CheryVehicleSDKTests/vehicle_capability_vectors.json',
    'android/src/test/resources/vehicle_capability_vectors.json', 'harmony/tests/vehicle_capability_vectors.json',
]
parser = argparse.ArgumentParser()
parser.add_argument('--check', action='store_true')
args = parser.parse_args()
source = (ROOT / 'protocol/vehicle_capability_vectors.json').read_bytes()
for name in TARGETS:
    p = ROOT / name
    if args.check:
        if not p.is_file() or p.read_bytes() != source:
            raise SystemExit('Fixture differs: ' + name)
    else:
        p.parent.mkdir(parents=True, exist_ok=True)
        p.write_bytes(source)
print('Checked six capability fixtures' if args.check else 'Updated six capability fixtures')
