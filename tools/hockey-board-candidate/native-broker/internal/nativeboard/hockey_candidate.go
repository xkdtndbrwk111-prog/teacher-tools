package nativeboard

import (
	"encoding/json"
	"errors"
)

type HockeyLiveSeat struct {
	Number    int    `json:"number"`
	Status    string `json:"status"`
	Score     *int   `json:"score"`
	Connected *bool  `json:"connected"`
}
type HockeyLiveMatch struct {
	Slot        int              `json:"slot"`
	State       string           `json:"state"`
	RemainingMS *int             `json:"remainingMs"`
	Students    []HockeyLiveSeat `json:"students"`
}
type HockeyFinalSeat struct {
	Number    int    `json:"number"`
	Character string `json:"character"`
	Score     *int   `json:"score"`
	Outcome   string `json:"outcome"`
}
type HockeyFinalMatch struct {
	Slot     int               `json:"slot"`
	Decision string            `json:"decision"`
	Reason   string            `json:"reason"`
	Students []HockeyFinalSeat `json:"students"`
}
type HockeyFinal struct {
	Matches []HockeyFinalMatch `json:"matches"`
	Pending *int               `json:"pending"`
}

func validateHockeyRoom(r *SafeRoom, control bool) error {
	bad := func() error { return errors.New("invalid hockey projection") }
 nums:=make([]int,r.Seats);for i:=range nums{nums[i]=i+1};if r.Roster!=nil{if !validRoomRoster(r.Roster,r.Seats){return bad()};for i,p:=range r.Roster.Students{nums[i]=p.Number}}
	if r.Phase != "waiting" || !r.Available || !control || r.Joined == nil || r.Connected == nil || *r.Joined != r.Seats || *r.Connected != r.Seats || !r.Classes[0].Ready {
		r.CanStart = false
	}
	if !r.Available {
		r.CanStart = false
		r.Joined = nil
		r.Connected = nil
		r.LiveStudents = nil
		r.HockeyMatches = nil
		r.RemainingMS = nil
		r.Final = nil
		return nil
	}
	if r.SharedMetrics != nil {
		return bad()
	}
	if r.HockeyMatches != nil {
		if r.Phase != "waiting" && r.Phase != "countdown" && r.Phase != "playing" || len(r.HockeyMatches) != r.Seats/2 || r.Joined == nil || r.Connected == nil || r.LiveStudents == nil {
			return bad()
		}
		joined, connected, idx := 0, 0, 0
		for i, m := range r.HockeyMatches {
			if m.Slot != i+1 || len(m.Students) > 2 {
				return bad()
			}
			status := "waiting"
			switch m.State {
			case "waiting", "countdown":
				if m.RemainingMS != nil {
					return bad()
				}
			case "live", "paused", "resume", "finished":
				status = "playing"
				if m.State == "finished" {
					status = "finished"
				}
				if len(m.Students) != 2 || m.RemainingMS == nil || *m.RemainingMS < 0 || *m.RemainingMS > 90000 {
					return bad()
				}
			default:
				return bad()
			}
			last := 0
			for _, p := range m.Students {
				if p.Number <= last || (p.Number != nums[2*i] && p.Number != nums[2*i+1]) || p.Score == nil || *p.Score < 0 || *p.Score > 5 || p.Connected == nil || p.Status != status || status == "waiting" && *p.Score != 0 || idx >= len(r.LiveStudents) {
					return bad()
				}
				q := r.LiveStudents[idx]
				if q.Number != p.Number || q.Status != p.Status || q.Score != *p.Score || q.Connected != *p.Connected {
					return bad()
				}
				last = p.Number
				idx++
				joined++
				if *p.Connected {
					connected++
				}
			}
		}
		if joined != *r.Joined || connected != *r.Connected || idx != len(r.LiveStudents) {
			return bad()
		}
		if r.RemainingMS != nil && (*r.RemainingMS < 0 || *r.RemainingMS > 90000) {
			return bad()
		}
	} else {
		r.LiveStudents = nil
		r.RemainingMS = nil
	}
	if r.Final != nil {
		f := r.Final
		if r.Phase != "results" || f.Hockey == nil || f.Reason != "class-complete" || f.WinnerNumber != nil || len(f.Hockey.Matches) != r.Seats/2 || f.Hockey.Pending == nil || len(f.Students) != r.Seats {
			return bad()
		}
		pending := 0
		for i, m := range f.Hockey.Matches {
			if m.Slot != i+1 || len(m.Students) != 2 {
				return bad()
			}
			if m.Decision == "pending" {
				if m.Reason != "disconnect-timeout" && m.Reason != "teacher-stop" {
					return bad()
				}
				pending++
			} else if m.Decision != "final" || (m.Reason != "score-5" && m.Reason != "time" && m.Reason != "golden-goal") {
				return bad()
			}
			for j, p := range m.Students {
				if p.Number != nums[2*i+j] || p.Score == nil || *p.Score < 0 || *p.Score > 5 || !validHockeyCharacter(p.Character) || f.Students[2*i+j].Number != p.Number || f.Students[2*i+j].Score == nil || *f.Students[2*i+j].Score != *p.Score || f.Students[2*i+j].Status != p.Outcome || f.Students[2*i+j].Rank != nil {
					return bad()
				}
				if m.Decision == "pending" && p.Outcome != "undecided" || m.Decision == "final" && p.Outcome != "win" && p.Outcome != "loss" && p.Outcome != "draw" {
					return bad()
				}
			}
			a, b := m.Students[0], m.Students[1]
			if m.Decision == "final" {
				if m.Reason == "score-5" && *a.Score != 5 && *b.Score != 5 {
					return bad()
				}
				if *a.Score == *b.Score {
					if m.Reason != "time" || a.Outcome != "draw" || b.Outcome != "draw" {
						return bad()
					}
				} else if *a.Score > *b.Score {
					if a.Outcome != "win" || b.Outcome != "loss" {
						return bad()
					}
				} else if a.Outcome != "loss" || b.Outcome != "win" {
					return bad()
				}
			}
		}
		if *f.Hockey.Pending != pending {
			return bad()
		}
	}
	return nil
}

func validHockeyCharacter(c string) bool {
	switch c {
	case "HOJA", "NAHANSANG", "SUMAKSAE", "CHILJIDO_ELDER", "MURYEONG_KING", "BANGASAYUSANG", "GWANGGAETO_KING":
		return true
	}
	return false
}

// Raw pointer fields distinguish a missing value from a real zero.
func hockeyRawScoresPresent(raw []byte) bool {
	var v struct {
		LiveStudents []struct {
			Score     *int  `json:"score"`
			Connected *bool `json:"connected"`
		} `json:"liveStudents"`
	}
	if json.Unmarshal(raw, &v) != nil {
		return false
	}
	for _, p := range v.LiveStudents {
		if p.Score == nil || p.Connected == nil {
			return false
		}
	}
	return true
}
