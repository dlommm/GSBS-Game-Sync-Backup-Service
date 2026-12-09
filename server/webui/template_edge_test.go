package webui

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/gsbs/gsbs/server/store"
)

func TestAdminJobsPartialAfterSync(t *testing.T) {
	tmpl := parseTemplates()
	now := time.Now().UTC().Format(time.RFC3339)
	cases := []map[string]interface{}{
		{
			"RecentJobs": []store.JobRun{{
				JobName: "pcgw_sync", StartedAt: now, FinishedAt: now,
				Status: "partial", EntriesCount: 5000,
				ErrorMessage: "some games failed: {{invalid template-ish}}",
			}},
			"JobRunning": false, "JobProgressPages": 0, "JobProgressTotal": 10000,
			"JobGamesSkipped": 42, "LastSuccessfulSyncAt": now, "CSRFToken": "csrf",
			"IdleRunsNeeded": 11, "IdleTotalETASec": 3600, "IdlePerRunETASec": 330,
			"CatalogStats": map[string]int{"RemoteTotal": 55000, "LocalTotal": 3945, "MissingLocal": 50816, "DeadLetter": 0},
		},
		{
			"RecentJobs": []store.JobRun{{Status: "success", StartedAt: now, FinishedAt: now}},
			"JobRunning": true, "JobProgressPages": 9000, "JobProgressTotal": 10000,
			"JobGamesSkipped": 3, "CSRFToken": "csrf",
			"JobPhaseLabel": "Phase 2: Parsing game data", "JobETAMin": 5, "JobETASec": 300,
		},
	}
	for i, data := range cases {
		var buf bytes.Buffer
		if err := tmpl.ExecuteTemplate(&buf, "partials/admin_jobs.html", data); err != nil {
			t.Fatalf("case %d: %v", i, err)
		}
	}
}

func TestAdminPCGWJobStatusEmbedded(t *testing.T) {
	tmpl := parseTemplates()
	data := adminPCGWData{
		PageData:         PageData{CSRFToken: "csrf", PageName: "admin_pcgw"},
		JobRunning:       true,
		JobProgressPages: 100,
		JobProgressTotal: 500,
		JobGamesSkipped:  2,
		BundleSyncSource: store.PCGWSyncSourceS3,
	}
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "partials/admin_pcgw_job_status.html", data); err != nil {
		t.Fatalf("embedded pcgw job status: %v", err)
	}
	if err := tmpl.ExecuteTemplate(&buf, "admin_pcgw.html", data); err != nil {
		t.Fatalf("admin_pcgw page during sync: %v", err)
	}
}

func TestAdminPCGWActionLabelsClarifyPhases(t *testing.T) {
	tmpl := parseTemplates()
	data := map[string]interface{}{
		"JobRunning":       false,
		"CSRFToken":        "csrf",
		"CapStatusText":    "Phase 2 parse/store cap: 5000 pages per run (default). Phase 1 uses a fast catalog probe on incremental syncs; full scan only when needed.",
		"LatestSyncRun":    nil,
		"CatalogStats":     map[string]int{"RemoteTotal": 0, "LocalTotal": 0, "MissingLocal": 0, "DeadLetter": 0},
		"MaxPagesPerRun":   5000,
		"JobETASec":        -1,
		"BundleSyncSource": store.PCGWSyncSourceS3,
	}
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "partials/admin_pcgw_actions.html", data); err != nil {
		t.Fatalf("render pcgw actions: %v", err)
	}
	html := buf.String()
	want := []string{
		"Incremental sync",
		"Refresh new games",
		"Auto catch-up",
		"Parse missing only",
		"Retry failed pages",
		"Refresh catalog only",
		"Full reparse",
	}
	for _, needle := range want {
		if !strings.Contains(html, needle) {
			t.Fatalf("expected rendered actions to include %q", needle)
		}
	}
}

func TestUALabel(t *testing.T) {
	cases := map[string]string{
		"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36":                                   "Chrome on Linux",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Safari/537.36 Edg/131.0":                   "Edge on Windows",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:132.0) Gecko/20100101 Firefox/132.0":                                                        "Firefox on Windows",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.1 Safari/605.1.15":                   "Safari on macOS",
		"Mozilla/5.0 (iPhone; CPU iPhone OS 18_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.1 Mobile/15E148 Safari/604.1": "Safari on iPhone",
		"Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Mobile Safari/537.36":                       "Chrome on Android",
		"node": "node",
		"   ":  "Unknown browser",
	}
	for ua, want := range cases {
		if got := uaLabel(ua); got != want {
			t.Errorf("uaLabel(%q) = %q, want %q", ua, got, want)
		}
	}
}
