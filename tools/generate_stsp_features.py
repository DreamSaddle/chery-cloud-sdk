#!/usr/bin/env python3
"""Generate six reviewed STSP builders from a common manifest; never contacts a server."""
import argparse,json,subprocess
from pathlib import Path
root=Path(__file__).resolve().parents[1]
parser=argparse.ArgumentParser();parser.add_argument('--check',action='store_true');args=parser.parse_args()
manifest=json.dumps(json.loads((root/'protocol/stsp_features.json').read_text()),ensure_ascii=False,separators=(',',':'))
files={'python':'python/src/chery_vehicle_sdk/stsp_features.py','swift':'apple/Sources/CheryVehicleSDK/STSPFeatures.swift','go':'go/stsp_features_generated.go','php':'php/src/STSPFeatures.php','kotlin':'android/src/main/kotlin/io/github/cheryvehiclesdk/STSPFeatures.kt','harmony':'harmony/chery/src/main/ets/STSPFeatures.ets'}
for language,target in files.items():
    template=(root/'tools/stsp_feature_templates'/f'{language}.txt').read_text()
    embedded=manifest.replace('$',"${'$'}") if language=='kotlin' else manifest
    value=template.replace('@@MANIFEST@@',embedded).replace('@@QUOTED@@',json.dumps(manifest,ensure_ascii=False))
    if language=='go':value=subprocess.run(['gofmt'],input=value,text=True,capture_output=True,check=True).stdout
    path=root/target
    if args.check:
        if not path.exists() or path.read_text()!=value:raise SystemExit('Generated file differs: '+target)
    else:path.write_text(value)
print('Checked six STSP builders' if args.check else 'Generated six STSP builders')
