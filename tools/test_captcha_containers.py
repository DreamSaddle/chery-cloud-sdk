"""Docker-only offline smoke: no provider, SMS, login or vehicle requests."""
import json,os,subprocess,time,urllib.error,urllib.request
compose=['docker','compose','-p','chery-captcha-ci','-f','services/captcha/compose.yml']
def call(*args):return subprocess.check_output(compose+list(args),text=True).strip()
for _ in range(60):
 try:
  with urllib.request.urlopen('http://127.0.0.1:6580/health',timeout=1) as r:
   if r.status==200:break
 except (OSError,urllib.error.URLError):time.sleep(1)
else:raise SystemExit('helper health timeout')
worker=call('ps','-q','worker');network=subprocess.check_output(['docker','inspect','--format','{{.HostConfig.NetworkMode}}',worker],text=True).strip();assert network=='none'
for body,token,status in [(b'{}','wrong',401),(b'{"phone":"10000000000"}',os.environ['CAPTCHA_SERVICE_TOKEN'],400)]:
 req=urllib.request.Request('http://127.0.0.1:6580/v1/captcha/solve',data=body,headers={'Authorization':'Bearer '+token,'Content-Type':'application/json'})
 try:urllib.request.urlopen(req,timeout=3);raise AssertionError('request unexpectedly accepted')
 except urllib.error.HTTPError as e:assert e.code==status
# Avoid shell quoting: pass code directly as an argv element.
source='from chery_vehicle_sdk.captcha_runtime import UnixWorkerRuntime; import os,json; print(json.dumps(UnixWorkerRuntime(os.environ["CAPTCHA_WORKER_SOCKET"]).run('+repr('TDC={getData(){return "synthetic"},getInfo(){return {info:"eks"}}};')+')))'
assert json.loads(call('exec','-T','service','python','-c',source))['collect']=='synthetic'
print('PASS: containers ready, authenticated API, no-network worker, Unix socket synthetic runtime')
