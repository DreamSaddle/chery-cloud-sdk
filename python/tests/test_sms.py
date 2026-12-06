import base64
import json
import unittest
from cryptography.hazmat.primitives.ciphers import Cipher, algorithms, modes
from cryptography.hazmat.primitives.padding import PKCS7
from chery_vehicle_sdk import CheryClient, MemoryStore, Session
from chery_vehicle_sdk.errors import BusinessError, ProtocolError, TransportError
from test_sdk import CONFIG, FakeHTTP, Response


def decrypt(text):
    blob = base64.b64decode(text.replace('-', '+'))
    d = Cipher(algorithms.AES(base64.b64decode(CONFIG.app_body_key_base64)), modes.CBC(blob[:16])).decryptor()
    raw = d.update(blob[16:]) + d.finalize()
    u = PKCS7(128).unpadder()
    return (u.update(raw) + u.finalize()).decode()


class SMSTests(unittest.TestCase):
    def client(self, handler):
        store = MemoryStore()
        http = FakeHTTP(handler)
        c = CheryClient(config=CONFIG, http=http, store=store)
        c.session = Session(phone='00000000000', app={'accessToken': 'old'}, sdk={'sdk_token': 'old-sdk'})
        return c, http, store

    def test_wire_and_session(self):
        bodies = []
        def handler(method, url, kwargs):
            self.assertTrue(url.startswith(CONFIG.auth_base))
            self.assertEqual(decrypt(kwargs['params']['encryptParam']), 'terminal=3')
            self.assertFalse(kwargs['allow_redirects'])
            bodies.append(json.loads(decrypt(kwargs['data'])))
            if url.endswith('/sms'):
                return Response({'status': 200, 'data': {'sent': True}})
            return Response({'status': 200, 'data': {'accessToken': 'new-sms', 'refreshToken': 'new-refresh'}})
        c, h, store = self.client(handler)
        device = c.session.device_id
        c.send_sms_code('00000000000', slide_verify_param={'scene': 'synthetic', 'proof': 'test'})
        self.assertEqual(c.session.sdk['sdk_token'], 'old-sdk')
        c.login_sms('00000000000', '001234')
        self.assertEqual(len(h.calls), 2)
        self.assertEqual(bodies[0], {'mobile': '00000000000', 'template': 'register_verification_code', 'slideVerifyParam': {'scene': 'synthetic', 'proof': 'test'}, 'version': CONFIG.app_version})
        self.assertEqual(bodies[1], {'mobile': '00000000000', 'verificationCode': '001234', 'source': 20, 'deviceModel': 'Google', 'deviceType': 'android', 'deviceId': device})
        self.assertEqual(c.session.app['accessToken'], 'new-sms')
        self.assertEqual(c.session.sdk, {})
        self.assertNotIn('001234', json.dumps(store.load()))

    def test_failure_preserves_session_and_does_not_retry(self):
        import requests
        for send, reply, error in [(True, None, TransportError), (False, {'status': 429}, BusinessError), (False, {'status': 200, 'data': {}}, ProtocolError)]:
            def handler(*args):
                if reply is None: raise requests.ConnectionError('synthetic')
                return Response(reply)
            c, h, store = self.client(handler)
            with self.assertRaises(error):
                if send: c.send_sms_code('00000000000')
                else: c.login_sms('00000000000', '001234')
            self.assertEqual(len(h.calls), 1)
            self.assertEqual(c.session.app['accessToken'], 'old')
            self.assertIsNone(store.load())

    def test_validation_no_network(self):
        c, h, _ = self.client(lambda *a: self.fail('unexpected request'))
        for phone, code in [('bad', '001234'), ('00000000000', '123'), ('00000000000', 123456)]:
            with self.assertRaises(ValueError): c.login_sms(phone, code)
        with self.assertRaises(ValueError): c.send_sms_code('00000000000', slide_verify_param='token')
        self.assertEqual(h.calls, [])
