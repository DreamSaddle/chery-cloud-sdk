#!/usr/bin/env python3
"""Build/check pure six-language health adapters from reviewed field and enum evidence."""
import argparse,json,subprocess
from pathlib import Path
root=Path(__file__).resolve().parents[1]
a=argparse.ArgumentParser();a.add_argument('--check',action='store_true');args=a.parse_args()
spec=json.loads((root/'protocol/vehicle_health_spec.json').read_text());compact=json.dumps(spec,ensure_ascii=False,separators=(',',':'))
paths={'python':'python/src/chery_vehicle_sdk/vehicle_health.py','swift':'apple/Sources/CheryVehicleSDK/VehicleHealth.swift','go':'go/vehicle_health_generated.go','php':'php/src/VehicleHealth.php','kotlin':'android/src/main/kotlin/io/github/cheryvehiclesdk/VehicleHealth.kt','harmony':'harmony/chery/src/main/ets/VehicleHealth.ets'}
for language,target in paths.items():
    value=(root/'tools/health_templates'/f'{language}.txt').read_text()
    embedded=repr(spec) if language=='python' else compact.replace('$',"${'$'}") if language=='kotlin' else compact
    value=value.replace('@@SPEC@@',embedded).replace('@@QUOTED@@',json.dumps(compact,ensure_ascii=False))
    if language=='go':value=subprocess.run(['gofmt'],input=value,text=True,capture_output=True,check=True).stdout
    p=root/target
    if args.check:
        if not p.exists() or p.read_text()!=value:raise SystemExit('Generated file differs: '+target)
    else:p.write_text(value)
print('Vehicle health adapters checked' if args.check else 'Generated six vehicle health adapters')
