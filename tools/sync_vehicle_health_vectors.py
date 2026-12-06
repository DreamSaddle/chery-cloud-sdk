#!/usr/bin/env python3
"""Copy/check reviewed health vectors without deriving expected output from parsers."""
import argparse
from pathlib import Path
root=Path(__file__).resolve().parents[1]
a=argparse.ArgumentParser();a.add_argument('--check',action='store_true');args=a.parse_args()
source=(root/'protocol/vehicle_health_vectors.json').read_bytes()
for folder in ['python/tests','go/testdata','php/tests','apple/Tests/CheryVehicleSDKTests','android/src/test/resources','harmony/tests']:
    p=root/folder/'vehicle_health_vectors.json'
    if args.check:
        if not p.exists() or p.read_bytes()!=source:raise SystemExit('Fixture differs: '+str(p))
    else:p.write_bytes(source)
print('Vehicle health vectors checked' if args.check else 'Vehicle health vectors synchronized')
