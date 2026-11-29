# Field beta repair — candidate only
- [x] Keep the original dashboard, legacy worker and pinned reader archive unchanged.
- [x] Candidate overlay pauses cloud/particle/character/house animation work during media playback; opaque backdrop removes the blur/compositing cost. Clock, timetable and bell handlers untouched.
- [x] Retain seasonal foreground if shared cloud assets fail; retry foreground errors with bounded backoff and display the foreground even without clouds.
- [x] Reader startup returns bounded Win32/HRESULT diagnostic in live mode; preserve early process exit code in session status. Existing offline fixture responses stay unchanged.
- [x] Add field smoke checks for real automatic seasonal canvas and focus activation/restoration.
- [ ] Windows CI and teacher PC acceptance; compare actual Canva meeting response, CPU/GPU and memory usage, book reader first open and bookmark resume, background auto selection and restart.
- [ ] Diagnose actual beta reader failure using exact displayed diagnostic; no claim that the reader failure itself is fixed.
- [ ] Investigate native mode persistence and external local photo-folder behavior separately if the report concerns those rather than automatic seasonal art.
- [ ] Freeze a fresh installer only after real PC acceptance. No production feed/main changes, no Smart App Control changes.
