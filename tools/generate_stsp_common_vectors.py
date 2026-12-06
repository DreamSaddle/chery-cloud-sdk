#!/usr/bin/env python3
"""Copy/check reviewed STSP control and capability fixtures across six SDKs."""
from pathlib import Path
import argparse
root=Path(__file__).resolve().parents[1]
parser=argparse.ArgumentParser();parser.add_argument('--check',action='store_true');args=parser.parse_args()
source=(root/'protocol/stsp_common_vectors.json').read_bytes()
for target in ['python/tests','go/testdata','php/tests','apple/Tests/CheryVehicleSDKTests','android/src/test/resources','harmony/tests']:
    path=root/target/'stsp_common_vectors.json'
    if args.check:
        if not path.exists() or path.read_bytes()!=source:raise SystemExit('Fixture differs: '+str(path))
    else:path.write_bytes(source)
print('STSP common fixtures checked' if args.check else 'STSP common fixtures updated')
