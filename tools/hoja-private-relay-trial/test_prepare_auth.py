import base64
import json
import time
import unittest
from unittest.mock import Mock
from prepare_auth import ENDPOINT, TrialError, claims, sign_in, membership_sql

def token(exp, sub="00000000-0000-0000-0000-000000000001", sid="10000000-0000-0000-0000-000000000001", role="authenticated"):
    raw=json.dumps({"sub":sub,"session_id":sid,"exp":exp,"role":role,"iss":ENDPOINT+"/auth/v1"}).encode()
    return "e30."+base64.urlsafe_b64encode(raw).decode().rstrip("=")+".synthetic"

class AuthPreparation(unittest.TestCase):
    def test_short_expiry_and_role(self):
        n=int(time.time())
        self.assertEqual(claims(token(n+600),n)[2],n+600)
        for t in (token(n+3600),token(n-1),token(n+600,role="service_role"),"bad"):
            with self.assertRaises(TrialError): claims(t,n)
        self.assertEqual(claims(token(n-120),n,expired=True)[2],n-120)
    def test_user_verified(self):
        n=int(time.time());jwt=token(n+600)
        call=Mock(side_effect=[{"access_token":jwt},{"id":"00000000-0000-0000-0000-000000000001","email":"hoja-relay-trial@invalid.test"}])
        rec=sign_in("synthetic","hoja-relay-trial@invalid.test","synthetic",n,call)
        self.assertEqual(rec[0],jwt)
        call=Mock(side_effect=[{"access_token":jwt},{"id":"different"}])
        with self.assertRaises(TrialError): sign_in("synthetic","hoja-relay-trial@invalid.test","synthetic",n,call)
    def test_sql_no_tokens(self):
        n=int(time.time())
        a=claims(token(n+600),n)
        b=claims(token(n+600,"00000000-0000-0000-0000-000000000002","10000000-0000-0000-0000-000000000002"),n)
        q=membership_sql("a"*48,{"board":("SECRET",*a),"p5":("SECRET",*b)},n)
        self.assertNotIn("SECRET",q)
        self.assertIn("join auth.sessions",q)
        with self.assertRaises(TrialError): membership_sql("invalid",{},n)
if __name__=="__main__": unittest.main()
