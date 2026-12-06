package audit

import (
	"encoding/json"
	"os"
	"sort"
)

// Change is a finding that appeared or disappeared since a baseline run.
type Change struct {
	Check   string  `json:"check"`
	Target  string  `json:"target,omitempty"`
	Finding Finding `json:"finding"`
}

type Diff struct {
	Baseline string   `json:"baseline"`
	New      []Change `json:"new"`
	Resolved []Change `json:"resolved"`
}

// LoadReport reads a JSON report written by an earlier run.
func LoadReport(path string) (*Report, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var rep Report
	return &rep, json.Unmarshal(b, &rep)
}

func findingKeys(rep *Report) map[string]Change {
	m := map[string]Change{}
	for _, r := range rep.Results {
		for _, f := range r.Findings {
			// Detail can carry counts that drift run to run; identity is check, target, title, location.
			m[r.ID+"\x00"+r.Target+"\x00"+f.Title+"\x00"+f.Location] = Change{r.ID, r.Target, f}
		}
	}
	return m
}

// Compare lists findings in rep that base lacks (New) and the reverse (Resolved).
func Compare(base, rep *Report, basePath string) Diff {
	b, c := findingKeys(base), findingKeys(rep)
	d := Diff{Baseline: basePath, New: []Change{}, Resolved: []Change{}}
	for k, v := range c {
		if _, ok := b[k]; !ok {
			d.New = append(d.New, v)
		}
	}
	reran := map[string]bool{}
	for _, r := range rep.Results {
		if r.Status == StatusPass || r.Status == StatusFail {
			reran[r.ID+"\x00"+r.Target] = true
		}
	}
	for k, v := range b {
		if _, ok := c[k]; !ok && reran[v.Check+"\x00"+v.Target] {
			d.Resolved = append(d.Resolved, v)
		}
	}
	less := func(s []Change) func(i, j int) bool {
		return func(i, j int) bool {
			if s[i].Check != s[j].Check {
				return s[i].Check < s[j].Check
			}
			return s[i].Finding.Location < s[j].Finding.Location
		}
	}
	sort.Slice(d.New, less(d.New))
	sort.Slice(d.Resolved, less(d.Resolved))
	return d
}
