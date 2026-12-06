import unittest,json,copy
from pathlib import Path
from chery_vehicle_sdk import chery_features,stsp_controls
class CheryFeatureTests(unittest.TestCase):
 def test_shared_evidence_cases(self):
  cases=json.loads(Path(__file__).with_name('vehicle_capability_vectors.json').read_text())['chery_feature_cases']
  for row in cases:
   before=copy.deepcopy(row);value=chery_features(row['vehicle'],row['permissions'])
   for path,expected in row['expected_paths'].items():
    actual=value
    for key in path.split('.'):actual=actual[key]
    self.assertEqual(actual,expected,(row['name'],path))
   self.assertEqual(row,before)
   self.assertNotIn('synthetic-address',json.dumps(value));self.assertNotIn('key.example',json.dumps(value))
 def test_existing_stsp_view_gets_sunroof_code(self):
  value=stsp_controls({'funs':[{'cmdCode':'00714'}]})['controls']['sunroof']
  self.assertEqual(value['permission_code'],'00714');self.assertIs(value['service_listed'],True);self.assertIsNone(value['hardware']);self.assertIsNone(value['account_authorized'])
