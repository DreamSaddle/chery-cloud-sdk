#!/usr/bin/env python3
"""Generate/check in-memory slider flow adapters. No solving or HTTP requests."""
from pathlib import Path
import argparse,json,subprocess
root=Path(__file__).resolve().parents[1];a=argparse.ArgumentParser();a.add_argument('--check',action='store_true');args=a.parse_args()
profile=json.loads((root/'protocol/slider_profile.json').read_text())
replacements={'@@PAGE_URL@@':profile['page_url'],'@@APPKEY@@':profile['appkey'],'@@SCENE@@':profile['scene'],'@@TTL@@':str(profile['ttl_seconds']),'@@MAX_BYTES@@':str(profile['max_message_bytes'])}
html=(root/'protocol/slider_page.html').read_text().replace('__SDK_PROVIDER_APP_ID__',profile['provider_app_id'])
paths={'python':'python/src/chery_vehicle_sdk/slider.py','swift':'apple/Sources/CheryVehicleSDK/SliderSession.swift','go':'go/slider_generated.go','php':'php/src/SliderSession.php','kotlin':'android/src/main/kotlin/io/github/cheryvehiclesdk/SliderSession.kt','harmony':'harmony/chery/src/main/ets/SliderSession.ets'}
for lang,target in paths.items():
    value=(root/'tools/slider_templates'/f'{lang}.txt').read_text().replace('@@PROFILE@@',repr(profile))
    for key,replacement in replacements.items():value=value.replace(key,replacement)
    if lang=='python':literal=repr(html)
    elif lang=='go':literal='`'+html+'`'
    elif lang=='php':literal="'"+html.replace('\\','\\\\').replace("'","\\'")+"'"
    else:literal=json.dumps(html,ensure_ascii=False).replace('$','\\$') if lang=='kotlin' else json.dumps(html,ensure_ascii=False)
    value=value.replace('@@HTML_LITERAL@@',literal)
    if lang=='go':value=subprocess.run(['gofmt'],input=value,text=True,capture_output=True,check=True).stdout
    p=root/target
    if args.check:
        if not p.exists() or p.read_text()!=value:raise SystemExit('Generated slider differs: '+target)
    else:p.write_text(value)
print('Checked six slider flows' if args.check else 'Generated six slider flows')

asset=root/'harmony/chery/src/main/resources/rawfile/chery_slider.html'
if args.check:
    if not asset.exists() or asset.read_text()!=html:raise SystemExit('Harmony lightweight page differs')
else:asset.write_text(html)
