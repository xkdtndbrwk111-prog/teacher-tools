#!/usr/bin/env python3
"""USB-only approved synthetic pairing and read-only health; no credential files."""
import argparse
import getpass
import hashlib
import http.client
import ipaddress
import json
import re
import secrets
import socket
import ssl
import sys
import time
import warnings

class Stop(Exception):
    pass

def require(ok, label):
    if not ok:
        raise Stop(label)

def hexn(v, n):
    return isinstance(v, str) and re.fullmatch('[0-9a-f]{%d}' % n, v) is not None

class Client:
    def __init__(self, port, ip, pin):
        self.addr = ('127.0.0.1', port)
        self.ip = ip
        self.pin = pin
        self.host = ip + ':28864'
        # First handshake only observes certificate. No application bytes.
        c = ssl.SSLContext(ssl.PROTOCOL_TLS_CLIENT)
        c.check_hostname = False
        c.verify_mode = ssl.CERT_NONE
        c.minimum_version = ssl.TLSVersion.TLSv1_2
        with socket.create_connection(self.addr, timeout=4) as raw:
            with c.wrap_socket(raw, server_hostname=ip) as s:
                der = s.getpeercert(binary_form=True)
        require(der and hashlib.sha256(der).hexdigest() == pin, 'PIN mismatch')
        # Only the independently pinned leaf is trusted, with IP SAN and validity checks.
        self.ctx = ssl.SSLContext(ssl.PROTOCOL_TLS_CLIENT)
        self.ctx.minimum_version = ssl.TLSVersion.TLSv1_2
        self.ctx.load_verify_locations(cadata=ssl.DER_cert_to_PEM_cert(der))

    def call(self, method, path, body=None, board=None, token=None):
        require((method, path) in {
            ('GET','/board/v1/me'), ('GET','/board/v1/transport/state'),
            ('POST','/board/v1/pair/request'), ('POST','/board/v1/pair/claim')
        }, 'route denied')
        data = b'' if body is None else json.dumps(body, separators=(',',':')).encode('ascii')
        headers = [f'{method} {path} HTTP/1.1', f'Host: {self.host}', 'Connection: close']
        if body is not None:
            headers.extend(['Content-Type: application/json', f'Content-Length: {len(data)}'])
        if token is not None:
            require(hexn(board,48) and hexn(token,64), 'invalid identity')
            headers.extend(['Authorization: Bearer '+token, 'X-Hoja-Board-ID: '+board])
        with socket.create_connection(self.addr, timeout=4) as raw:
            with self.ctx.wrap_socket(raw, server_hostname=self.ip) as s:
                require(hashlib.sha256(s.getpeercert(binary_form=True)).hexdigest()==self.pin, 'PIN changed')
                s.sendall(('\r\n'.join(headers)+'\r\n\r\n').encode('ascii')+data)
                res = http.client.HTTPResponse(s)
                res.begin()
                status = res.status
                payload = res.read(8193)
                res.close()
        require(len(payload)<=8192, 'oversize reply')
        if status != 200:
            return status, {}
        obj = json.loads(payload)
        require(isinstance(obj,dict), 'invalid JSON reply')
        return status,obj

def read_code_hidden():
    # getpass can fall back to echoed input when a terminal cannot disable echo.
    # Turn that warning into an error BEFORE it can prompt or read the code.
    with warnings.catch_warnings():
        warnings.simplefilter('error', getpass.GetPassWarning)
        try:
            return getpass.getpass('8-digit code (hidden): ')
        except getpass.GetPassWarning:
            raise Stop('secure hidden input unavailable') from None


def session(c, read_code, confirm, emit, samples=31, interval=2, clock=time.monotonic, sleep=time.sleep):
    st,_ = c.call('GET','/board/v1/me')
    require(st==403,'unauthenticated rejection expected')
    emit('Pinned HTTPS / unauthenticated rejection PASS')
    board=secrets.token_hex(24)
    code=read_code()
    require(isinstance(code,str) and re.fullmatch('[0-9]{8}',code), 'invalid code')
    st,r = c.call('POST','/board/v1/pair/request',{'code':code,'boardId':board})
    del code
    require(st==200 and hexn(r.get('requestId'),48) and hexn(r.get('claim'),64),'pair request failed')
    emit('Board ID for manual approval: '+board)
    emit('Compare full ID and enter its LAST EIGHT on the phone. Do not share the code or token.')
    require(confirm(),'approval cancelled')
    st,cl=c.call('POST','/board/v1/pair/claim',{'requestId':r['requestId'],'claim':r['claim']})
    del r
    require(st==200 and cl.get('boardId')==board and cl.get('classId')=='field-class' and hexn(cl.get('token'),64),'claim failed or wrong scope')
    token=cl['token']; del cl
    st,me=c.call('GET','/board/v1/me',board=board,token=token)
    require(st==200 and me.get('boardId')==board and me.get('classId')=='field-class','identity mismatch')
    emit('Approved synthetic identity PASS')
    start=clock()
    first=None
    for n in range(samples):
        # Sample at both endpoints; a final sleep is not a verified health read.
        sleep(max(0,start+n*interval-clock()))
        t=clock()
        st,state=c.call('GET','/board/v1/transport/state',board=board,token=token)
        f=state.get('fence')
        boot=state.get('p5Boot')
        require(st==200 and hexn(boot,48) and isinstance(f,dict),'health failed')
        # Newly paired board has no active fence. This diagnostic never activates.
        require(type(f.get('epoch')) is int and f['epoch']==0 and f.get('path')=='' and f.get('boot')=='' and f.get('requestId')=='','unexpected active fence')
        if first is None: first=boot
        require(boot==first,'P5 boot changed')
        emit(f'HEALTH {n+1}/{samples} HTTP 200 {(clock()-t)*1000:.1f} ms')
    emit(f'USB AUTHENTICATED HEALTH PASS; {samples} reads over {clock()-start:.1f} s; no activation, game or cloud tested.')

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument('--port',required=True,type=int)
    p.add_argument('--ip',required=True)
    p.add_argument('--pin',required=True)
    a=p.parse_args()
    try:
        require(1<=a.port<=65535,'invalid port')
        ip=ipaddress.IPv4Address(a.ip)
        require(any(ip in ipaddress.IPv4Network(n) for n in ('10.0.0.0/8','172.16.0.0/12','192.168.0.0/16')),'private IPv4 required')
        pin=re.sub(r'[:\s]','',a.pin).lower()
        require(hexn(pin,64),'invalid pin')
        require(sys.stdin.isatty() and sys.stderr.isatty(),'interactive console required')
        require(input('Fresh isolated synthetic class; approved cleanup plan ready? Type YES: ')=='YES','cancelled')
        c=Client(a.port,str(ip),pin)
        session(c,read_code_hidden,
                lambda:input('Approved on phone? Type YES to claim ONCE: ')=='YES',print)
        return 0
    except Stop as e:
        print('STOP:',str(e),file=sys.stderr)
    except (OSError,ValueError,http.client.HTTPException,KeyboardInterrupt,EOFError) as e:
        print('STOP:',type(e).__name__,file=sys.stderr)
    finally:
        print('No client credential file created. Check/revoke the isolated server-side binding before reuse; do not auto-retry ambiguous claims.')
    return 1

if __name__=='__main__':
    sys.exit(main())
