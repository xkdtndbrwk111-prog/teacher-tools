package main

import (
	"context"
	"sync"
	"time"
)

// heartbeatOnce re-authenticates every previously discovered server. Stored
// endpoints are hints only; a fresh P2 HMAC challenge is required for liveness.
func (m *Main) heartbeatOnce() {
	m.mu.RLock()
	type target struct{id,endpoint string}
	targets:=make([]target,0,len(m.data.ServerStates))
	for id,s:=range m.data.ServerStates {targets=append(targets,target{id,s.Endpoint})}
	m.mu.RUnlock()
	var wg sync.WaitGroup
	for _,t:=range targets {t:=t;wg.Add(1);go func(){defer wg.Done();_ = m.discover(t.id,t.endpoint)}()}
	wg.Wait()
	var recoverWG sync.WaitGroup
	for _,t:=range targets {
		if m.cfg.Servers[t.id].ControlEndpoint=="" {continue}
		t:=t;recoverWG.Add(1);go func(){defer recoverWG.Done();m.recoverServerResults(t.id)}()
	}
	recoverWG.Wait()
}
func (m *Main) startHeartbeat(ctx context.Context,interval time.Duration) {
	if interval<time.Second {interval=time.Second}
	go func(){
		m.heartbeatOnce()
		t:=time.NewTicker(interval);defer t.Stop()
		for {select{case <-ctx.Done():return;case <-t.C:m.heartbeatOnce()}}
	}()
}
