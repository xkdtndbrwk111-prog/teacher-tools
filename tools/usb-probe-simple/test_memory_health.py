"""Pure diagnostic state tests. No device, network, P5, credentials or cloud."""
import getpass
import unittest
import warnings
from unittest.mock import patch
from HOJA_USB_Health_Memory import Stop, session, read_code_hidden

ME = '/board/v1/me'
REQUEST = '/board/v1/pair/request'
CLAIM = '/board/v1/pair/claim'
STATE = '/board/v1/transport/state'

class FakeClock:
    def __init__(self):
        self.now = 0
    def clock(self):
        return self.now
    def sleep(self, seconds):
        self.now += seconds

class FakeClient:
    def __init__(self, failure=None, clock=None):
        self.failure = failure
        self.calls = []
        self.board = None
        self.reads = 0
        self.times = []
        self.clock = clock
    def call(self, method, path, body=None, board=None, token=None):
        self.calls.append((method, path))
        if path == ME and board is None:
            return (200 if self.failure == 'unauth' else 403), {}
        if path == REQUEST:
            self.board = body['boardId']
            return (403, {}) if self.failure == 'request' else (200, {'requestId':'a'*48, 'claim':'b'*64})
        if path == CLAIM:
            if self.failure == 'claim':
                return 403, {}
            if self.failure == 'claim-lost':
                raise OSError('synthetic lost response')
            return 200, {'boardId':self.board, 'classId':'wrong' if self.failure == 'scope' else 'field-class', 'token':'c'*64}
        if path == ME:
            return 200, {'boardId':'wrong' if self.failure == 'identity' else self.board, 'classId':'field-class'}
        if path == STATE:
            self.reads += 1
            if self.clock:
                self.times.append(self.clock())
            if self.reads == 2 and self.failure == 'disconnect':
                raise OSError('synthetic disconnect')
            if self.reads == 2 and self.failure == 'read':
                return 403, {}
            return 200, {'p5Boot':('e' if self.failure == 'boot' and self.reads > 1 else 'd')*48,
                         'fence':{'epoch':1 if self.failure == 'fence' else 0,'path':'','boot':'','requestId':''}}
        raise AssertionError('unexpected route')

class HealthTests(unittest.TestCase):
    def run_session(self, client, confirm=True, code='12345678', samples=3, interval=2, clock=None):
        clock = clock or FakeClock()
        return session(client, lambda:code, lambda:confirm, self.messages.append,
                       samples=samples, interval=interval, clock=clock.clock, sleep=clock.sleep)
    def setUp(self):
        self.messages = []
    def assert_no_pass(self):
        self.assertFalse(any('USB AUTHENTICATED HEALTH PASS' in m for m in self.messages))
    def test_sixty_seconds_includes_final_read(self):
        clock = FakeClock()
        c = FakeClient(clock=clock.clock)
        self.run_session(c, samples=31, clock=clock)
        self.assertEqual(c.times, list(range(0,61,2)))
        self.assertIn('31 reads over 60.0 s', self.messages[-1])
        self.assertEqual(c.calls.count(('POST',CLAIM)),1)
        self.assertNotIn('c'*64, '\n'.join(self.messages))
    def test_failures_stop_without_retry(self):
        for fault, expected_claim, exc in [
            ('unauth',0,Stop), ('request',0,Stop), ('claim',1,Stop), ('claim-lost',1,OSError),
            ('scope',1,Stop), ('identity',1,Stop), ('fence',1,Stop), ('boot',1,Stop),
            ('read',1,Stop), ('disconnect',1,OSError)]:
            with self.subTest(fault=fault):
                self.messages = []
                c = FakeClient(fault)
                with self.assertRaises(exc):
                    self.run_session(c)
                self.assertEqual(c.calls.count(('POST',CLAIM)),expected_claim)
                self.assertLessEqual(c.calls.count(('POST',REQUEST)),1)
                self.assert_no_pass()
    def test_cancel_does_not_claim(self):
        c = FakeClient()
        with self.assertRaises(Stop):
            self.run_session(c, confirm=False)
        self.assertNotIn(('POST',CLAIM), c.calls)
        self.assert_no_pass()
    def test_invalid_code_does_not_request(self):
        c = FakeClient()
        with self.assertRaises(Stop):
            self.run_session(c, code='bad')
        self.assertNotIn(('POST',REQUEST), c.calls)
        self.assert_no_pass()
    def test_getpass_no_echo_fallback(self):
        def warn_then_read(*args):
            warnings.warn('synthetic fallback',getpass.GetPassWarning)
            self.fail('would read echoed code')
        with patch('getpass.getpass',side_effect=warn_then_read):
            with self.assertRaisesRegex(Stop,'secure hidden input unavailable'):
                read_code_hidden()
    def test_last_sample_disconnect_is_failure(self):
        c = FakeClient('disconnect')
        with self.assertRaises(OSError):
            self.run_session(c,samples=2)
        self.assert_no_pass()

if __name__ == '__main__':
    unittest.main()
