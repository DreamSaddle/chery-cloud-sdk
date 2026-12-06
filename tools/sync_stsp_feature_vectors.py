#!/usr/bin/env python3
"""Synchronize reviewed golden vectors; expected commands are not derived from builders."""
import argparse
from pathlib import Path
root=Path(__file__).resolve().parents[1]
parser=argparse.ArgumentParser();parser.add_argument('--check',action='store_true');args=parser.parse_args()
source=(root/'protocol/stsp_feature_vectors.json').read_bytes()
for folder in ['python/tests','go/testdata','php/tests','apple/Tests/CheryVehicleSDKTests','android/src/test/resources','harmony/tests']:
    path=root/folder/'stsp_feature_vectors.json'
    if args.check:
        if not path.exists() or path.read_bytes()!=source:raise SystemExit('Fixture differs: '+str(path))
    else:path.write_bytes(source)
print('STSP feature vectors checked' if args.check else 'STSP feature vectors synchronized')
