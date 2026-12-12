#!/usr/bin/env python3
"""Join P3 scenario output with device-owned telemetry without inventing samples."""
import argparse, datetime, json, re, statistics

def ts(s):
    return datetime.datetime.fromisoformat(s.replace('Z', '+00:00')).timestamp()*1000

def ticks(line):
    fields=line[line.rfind(')')+2:].split()
    return int(fields[11])+int(fields[12])

def resource(rows, key, start, end, hz):
    chosen=[x for x in rows if start <= x['epoch_ms'] <= end]
    rss=[int(m.group(1)) for x in chosen if (m:=re.search(r'VmRSS:\s*(\d+)', x[key+'_status']))]
    cpus=[]
    for a,b in zip(chosen,chosen[1:]):
        elapsed=(b['elapsed_ms']-a['elapsed_ms'])/1000
        diff=ticks(b[key+'_stat'])-ticks(a[key+'_stat'])
        if elapsed>0 and diff>=0: cpus.append(diff/hz/elapsed*100)
    return {'rss_kb_min':min(rss) if rss else None,'rss_kb_max':max(rss) if rss else None,'cpu_window_mean_pct':statistics.mean(cpus) if cpus else None,'cpu_window_max_pct':max(cpus) if cpus else None,'cpu_windows':len(cpus)}

def main():
    p=argparse.ArgumentParser();p.add_argument('--events',required=True);p.add_argument('--telemetry',required=True);p.add_argument('--hz',type=int,default=100);a=p.parse_args()
    with open(a.events) as f: scenarios=[x for line in f if (x:=json.loads(line)).get('type')=='scenario']
    with open(a.telemetry) as f: rows=[json.loads(line) for line in f]
    for x in scenarios:
        begin,end=ts(x['started_at']),ts(x['at']);s=[r for r in rows if begin<=r['epoch_ms']<=end]
        x['resources']={'app':resource(rows,'app',begin,end,a.hz),'server':resource(rows,'server',begin,end,a.hz),'temperature_c_min':min((r['temperature_tenths_c']/10 for r in s),default=None),'temperature_c_max':max((r['temperature_tenths_c']/10 for r in s),default=None),'plugged_values':sorted(set(r['plugged'] for r in s)),'battery_status_values':sorted(set(r['battery_status'] for r in s)),'samples':len(s)}
        print(json.dumps(x,ensure_ascii=False))
if __name__=='__main__':main()
