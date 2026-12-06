#!/usr/bin/env python3
"""Generate pure channel-separated capability adapters. No network or controls."""
from pathlib import Path
import argparse,json,subprocess
root=Path(__file__).resolve().parents[1];p=argparse.ArgumentParser();p.add_argument('--check',action='store_true');args=p.parse_args();spec=json.loads((root/'protocol/chery_feature_profile.json').read_text());compact=json.dumps(spec,separators=(',',':'))
paths={'python':'python/src/chery_vehicle_sdk/chery_features.py','go':'go/chery_features.go','php':'php/src/CheryFeatures.php','swift':'apple/Sources/CheryVehicleSDK/CheryFeatures.swift','kotlin':'android/src/main/kotlin/io/github/cheryvehiclesdk/CheryFeatures.kt','harmony':'harmony/chery/src/main/ets/CheryFeatures.ets'}
for lang,path in paths.items():
 literal=repr(spec) if lang=='python' else '`'+compact+'`' if lang=='go' else "'"+compact.replace("'","\\'")+"'" if lang=='php' else json.dumps(compact)
 source=(root/'tools/chery_feature_templates'/f'{lang}.txt').read_text().replace('@@SPEC@@',literal)
 if lang=='go':source=subprocess.run(['gofmt'],input=source,text=True,capture_output=True,check=True).stdout
 target=root/path
 if args.check:
  if not target.exists() or target.read_text()!=source:raise SystemExit('Generated feature adapter differs: '+path)
 else:target.write_text(source)
print('Checked six feature adapters' if args.check else 'Generated six feature adapters')
