import unittest
from chery_vehicle_sdk import BusinessError, UnsupportedFeature
from test_sdk import client_for, Response, VIN

CASES = {
    'lock': ('lockControl', {'lockType': '0'}),
    'unlock': ('lockControl', {'lockType': '1'}),
    'window_open': ('windowControl', {'controlType': '1'}),
    'window_close': ('windowControl', {'controlType': '0'}),
    'window_vent': ('windowControl', {'controlType': '2'}),
    'air_on': ('airControl', {'airType': '0', 'airControlType': '1', 'temperature': '25', 'times': '5'}),
    'air_off': ('airControl', {'airType': '0', 'airControlType': '0'}),
}

class QQControlTests(unittest.TestCase):
    def test_charging_schedule_and_switches(self):
        for enabled, plan_enabled in ((True, True), (False, True), (True, False)):
            def handler(method, url, kw):
                self.assertTrue(url.endswith('/asc/v1/vc/chargeAppointControl'))
                body = kw['json']
                self.assertEqual(body['mainSwitch'], int(enabled))
                self.assertEqual(body['chargeAppointPlans'], [{'switchStatus': int(plan_enabled), 'startTime': 1435, 'timeConsuming': 545, 'cycleData': [1, 2, 3, 4, 5, 6, 7]}])
                return Response({'code': 'A00079'})
            c, h = client_for(handler)
            c.set_qq_charge_schedule(VIN, '23:55', '09:00', list(range(1,8)), enabled=enabled, plan_enabled=plan_enabled)
            self.assertEqual(len(h.calls), 1)
        for enabled in (True, False):
            def handler(method, url, kw):
                self.assertTrue(url.endswith('/asc/v1/vc/chargeStartStopControl'))
                self.assertEqual(kw['json']['controlType'], '1' if enabled else '0')
                return Response({'code': 'A00079'})
            c, h = client_for(handler)
            with self.assertRaises(UnsupportedFeature): c.control_qq_charging(VIN, enabled)
            self.assertEqual(len(h.calls), 0)
            c.control_qq_charging(VIN, enabled, allow_unverified=True)
            self.assertEqual(len(h.calls), 1)
        c, h = client_for(lambda method, url, kw: Response({'code': '000000', 'body': {'plans': [], 'chargeSwitchStatus': '0'}}))
        self.assertEqual(c.qq_charge_schedule(VIN)['chargeSwitchStatus'], '0')
        self.assertTrue(h.calls[0][1].endswith('/asd/v1/vehicle/charge'))

    def test_invalid_charging_schedule_never_writes(self):
        c, h = client_for(lambda *a: self.fail('Unexpected request'))
        for start,end,days in [('24:00','09:00',[1]),('23:55\n','09:00',[1]),('9:00','10:00',[1]),('09:00','09:00',[1]),('23:55','09:00',[]),('23:55','09:00',[1,1]),('23:55','09:00',[0]),('23:55','09:00',[8]),('23:55','09:00',[True])]:
            with self.assertRaises(ValueError): c.set_qq_charge_schedule(VIN,start,end,days)
        with self.assertRaises(ValueError): c.set_qq_charge_schedule(VIN,'23:55','09:00',[1],enabled=1)
        self.assertEqual(h.calls, [])

    def test_actions_skip_catalog_and_return_ticket_without_retry(self):
        for action, (path, params) in CASES.items():
            def handler(method, url, kw):
                self.assertTrue(url.endswith('/asc/v1/vc/' + path))
                body = dict(kw['json'])
                self.assertEqual(body.pop('vin'), VIN)
                seq = body.pop('seq')
                self.assertTrue(seq.startswith(VIN + '-'))
                self.assertEqual(body.pop('clientType'), 1)
                self.assertEqual(body, params)
                self.assertTrue(kw['headers']['Authorization'])
                return Response({'code': 'A00079'})
            c, h = client_for(handler)
            ticket = c.qq_control(VIN, action)
            self.assertTrue(ticket.accepted)
            self.assertEqual(ticket.action, action)
            self.assertEqual(len(h.calls), 1)

    def test_invalid_action_or_vin_makes_no_request(self):
        c, h = client_for(lambda *a: self.fail('Unexpected request'))
        for vin in ('', VIN + '\n', VIN.lower()):
            with self.assertRaises(ValueError): c.qq_control(vin, 'lock')
        for action in ('find_car', 'engine_start', '/asc/v1/vc/lockControl', ''):
            with self.assertRaises(UnsupportedFeature): c.qq_control(VIN, action)
        self.assertEqual(h.calls, [])

    def test_denial_retains_server_message_without_retry(self):
        c, h = client_for(lambda *a: Response({'code': 'A08980', 'message': '无操作权限'}))
        with self.assertRaises(BusinessError) as caught: c.qq_control(VIN, 'lock')
        self.assertEqual(caught.exception.server_message, '无操作权限')
        self.assertEqual(len(h.calls), 1)
