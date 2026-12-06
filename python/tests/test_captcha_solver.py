import io,json,os,shutil,socket,subprocess,sys,tempfile,time,unittest
from pathlib import Path
from unittest.mock import Mock
from chery_vehicle_sdk import CaptchaSolver,CaptchaTicket
from chery_vehicle_sdk.errors import ProtocolError
from chery_vehicle_sdk.captcha_service import CaptchaService
from chery_vehicle_sdk.captcha_runtime import MacSandboxRuntime,UnixWorkerRuntime
PHONE='10000000000';PROOF={'platform':4,'ticket':'synthetic-ticket','randstr':'synthetic-rand'}
class TestHelper(unittest.TestCase):
 def fake(self,value=None,status=200):
  http=Mock();response=Mock(status_code=status,content=b'{}');response.json.return_value=value or {'status':200,'data':PROOF};http.request.return_value=response;return http
 def test_private_request_bound_consume(self):
  h=self.fake();t=CaptchaSolver('https://helper.example','synthetic-token',http=h).solve(PHONE)
  args=h.request.call_args;self.assertEqual(args.args,('POST','https://helper.example/v1/captcha/solve'));self.assertEqual(args.kwargs['data'],'{}');self.assertFalse(args.kwargs['allow_redirects']);self.assertNotIn(PHONE,str(args));self.assertNotIn('synthetic-ticket',repr(t))
  with self.assertRaises(ProtocolError):t.consume('10000000001')
  self.assertEqual(t.consume(PHONE)['scene'],'nc_register_h5')
  with self.assertRaises(ProtocolError):t.consume(PHONE)
  self.assertEqual(h.request.call_count,1)
 def test_deadline_starts_before_http(self):
  now=[0];h=self.fake();h.request.side_effect=lambda *a,**k:(now.__setitem__(0,121) or self.fake().request.return_value)
  t=CaptchaSolver('https://helper.example','synthetic-token',http=h,clock=lambda:now[0]).solve(PHONE)
  with self.assertRaises(ProtocolError):t.consume(PHONE)
 def test_url_rejections(self):
  for u in ['http://helper.example','https://x@y.example','https://helper.example?x=1','https://helper.example/#x','https:///','https://helper.example\n']:
   with self.subTest(u=u),self.assertRaises(ValueError):CaptchaSolver(u,'token')
 def test_bad_proofs_and_no_retry(self):
  for change in [{'platform':True},{'ticket':'terror_fail'},{'randstr':''},{'ret':True},{'errorCode':1},{'scene':'other'},{'ticket':'x'*16385}]:
   h=self.fake({'status':200,'data':dict(PROOF,**change)})
   with self.assertRaises(ProtocolError):CaptchaSolver('https://helper.example','token',http=h).solve(PHONE)
   self.assertEqual(h.request.call_count,1)
 def test_service_auth_rate_and_body(self):
  factory=Mock();factory.return_value.solve_proof.return_value=PROOF;now=[0];s=CaptchaService('synthetic-helper-token-000000',factory,clock=lambda:now[0]);auth='Bearer synthetic-helper-token-000000'
  self.assertEqual(s.handle('no',{})[0],401);self.assertEqual(s.handle('中文',{})[0],401);self.assertEqual(s.handle(auth,{'phone':PHONE})[0],400);self.assertEqual(factory.call_count,0)
  self.assertEqual(s.handle(auth,{})[0],200);self.assertEqual(s.handle(auth,{})[0],429);now[0]=31;factory.return_value.solve_proof.side_effect=ValueError('private-detail');status,v=s.handle(auth,{});self.assertEqual(status,422);self.assertNotIn('private-detail',str(v))
 @unittest.skipUnless(sys.platform=='darwin' and shutil.which('node'),'macOS isolated runtime')
 def test_mac_runtime(self):
  r=MacSandboxRuntime();v=r.run('TDC={getData(){return "synthetic"},getInfo(){return {info:"eks"}}};');self.assertEqual(v['collect'],'synthetic')
  for script in ['TDC={getData(){return typeof process+":"+typeof require+":"+typeof fetch},getInfo(){return {info:"eks"}}};','eval("1")','while(true){}']:
   if script.startswith('TDC'):self.assertEqual(r.run(script)['collect'],'undefined:undefined:undefined')
   else:
    with self.assertRaises(ProtocolError):r.run(script)
 @unittest.skipUnless(shutil.which('node'),'Node required')
 def test_unix_bridge_synthetic_only(self):
  from chery_vehicle_sdk import captcha_runtime
  with tempfile.TemporaryDirectory() as d:
   path=d+'/worker.sock';worker=Path(captcha_runtime.__file__).with_name('captcha_worker.cjs');p=subprocess.Popen([shutil.which('node'),str(worker),'--socket'],env=dict(os.environ,CAPTCHA_WORKER_SOCKET=path),stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
   try:
    deadline=time.monotonic()+10
    while time.monotonic()<deadline:
     if p.poll() is not None:self.fail('Synthetic worker exited before readiness')
     probe=socket.socket(socket.AF_UNIX,socket.SOCK_STREAM)
     try:
      probe.settimeout(.2);probe.connect(path);break
     except OSError:time.sleep(.05)
     finally:probe.close()
    else:self.fail('Synthetic worker readiness timeout')
    self.assertEqual(UnixWorkerRuntime(path).run('TDC={getData(){return "local"},getInfo(){return {info:"eks"}}};')['tlg'],5)
   finally:p.terminate();p.wait(timeout=5)
try:
 import numpy as np
 from PIL import Image
 HAS_CV=True
except ImportError:HAS_CV=False
@unittest.skipUnless(HAS_CV,'Optional protocol dependencies')
class TestProtocol(unittest.TestCase):
 def engine(self,**kwargs):
  from chery_vehicle_sdk.protocol_captcha import ProtocolCaptchaSolver
  return ProtocolCaptchaSolver(runtime=Mock(),**kwargs)
 def test_geometry_and_ambiguity(self):
  rng=np.random.default_rng(17);bg=rng.integers(0,256,(40,100,3),dtype=np.uint8);sprite=np.dstack((bg[10:26,55:71],np.full((16,16),255,dtype=np.uint8)))
  def png(a):
   b=io.BytesIO();Image.fromarray(a).save(b,format='PNG');return b.getvalue()
  dyn={'bg_elem_cfg':{'sprite_pos':[0,0],'size_2d':[100,40]},'fg_elem_list':[{'id':1,'sprite_pos':[0,0],'size_2d':[16,16],'init_pos':[0,10],'move_cfg':{'data_type':['DynAnswerType_POS'],'move_factor':[1,0],'track_limit':'x>=0&&x<=80'}}]}
  e=self.engine();self.assertEqual(e._locate(png(bg),png(sprite),dyn,time.monotonic()+2)[0]['data'],'55,10')
  bg[10:26,20:36]=bg[10:26,55:71]
  with self.assertRaises(ProtocolError):e._locate(png(bg),png(sprite),dyn,time.monotonic()+2)
 def test_url_and_workload(self):
  import hashlib
  e=self.engine()
  for u in ['http://turing.captcha.qcloud.com/tdc.js','https://attacker.example/tdc.js','https://turing.captcha.qcloud.com/other']:
   with self.assertRaises(ProtocolError):e._url(u,'script')
  self.assertEqual(e._workload({'prefix':'synthetic','md5':hashlib.md5(b'synthetic3').hexdigest()},time.monotonic()+2)['pow_answer'],'synthetic3')
 def test_verification_single_submission(self):
  e=self.engine();p={'state':1,'sess':'synthetic','data':{'dyn_show_info':{'bg_elem_cfg':{'img_url':'x'},'sprite_url':'y'},'comm_captcha_cfg':{'tdc_path':'z'}}};e._request=Mock(side_effect=[json.dumps(p).encode(),b'bg',b'sprite',b'js',b'{"errorCode":"bad"}']);e._locate=Mock(return_value=[{'elem_id':1,'type':'DynAnswerType_POS','data':'1,1'}]);e._runtime.run.return_value={'collect':'c','tlg':1,'eks':'e'}
  with self.assertRaises(ProtocolError):e.solve_proof()
  self.assertEqual(sum(c.args[0]=='POST' for c in e._request.call_args_list),1)
 def test_ambiguous_never_verifies(self):
  from chery_vehicle_sdk.protocol_captcha import CaptchaUnresolved
  e=self.engine();p={'state':1,'data':{'dyn_show_info':{'bg_elem_cfg':{'img_url':'x'},'sprite_url':'y'},'comm_captcha_cfg':{}}};e._request=Mock(side_effect=[json.dumps(p).encode(),b'bg',b'sprite']*2);e._locate=Mock(side_effect=CaptchaUnresolved('CAPTCHA image candidate unresolved'))
  with self.assertRaises(ProtocolError):e.solve_proof()
  self.assertEqual(e._request.call_count,6);self.assertTrue(all(c.args[0]=='GET' for c in e._request.call_args_list))
