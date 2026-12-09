package webui

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/gsbs/gsbs/server/job"
	"github.com/gsbs/gsbs/server/logx"
	"github.com/gsbs/gsbs/server/notify"
	"github.com/gsbs/gsbs/server/store"
	"github.com/robfig/cron/v3"
)

type adminSettingsData struct {
	PageData
	TLSActive                 bool // this request arrived over TLS (native or via reverse proxy)
	NativeTLS                 bool // GSBS_TLS_CERT/GSBS_TLS_KEY are set on this process
	PCGWCron                  string
	PCGWCronSource            string
	PCGWCronDisabled          bool
	PCGWCronEnvOverride       bool
	PCGWCronNextRun           string
	PCGWTitleExcludesJSON     string
	PCGWPathExcludesJSON      string
	AutoRunFirstStart         bool
	LegacyPushProtection      bool
	BackupEnabled             bool
	BackupCron                string
	BackupKeep                int
	BackupIncludeCovers       bool
	BackupDirEnv              bool // GSBS_BACKUP_DIR pinned via environment
	BackupRunning             bool
	BackupLastRun             *store.JobRun
	NotifyWebhookURL          string
	NotifyDiscordURL          string
	NotifyNtfyURL             string
	NotifyStaleDays           string
	NotifyEventTypes          []string
	NotifyEventsChecked       map[string]bool
	RetentionOverridesJSON    string
	PCGWSyncSource            string
	PCGWBundleCron            string
	PCGWBundleURL             string
	PCGWBundleIncrementalFB   bool
	PCGWSyncSourceEnvOverride bool
	PCGWBundleCronEnvOverride bool
	PCGWBundleCronNextRun     string
	CoverCacheCount           int
	CoverRoot                 string
	CoversCleared             bool
}

func (h *WebHandler) serveAdminSettings(w http.ResponseWriter, r *http.Request) {
	userID, username, ok := h.requireAdmin(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	settings, _ := h.store.ListAdminSettings(ctx)

	data := adminSettingsData{
		PageData:                h.adminPageData(w, r, userID, username, "settings", "admin_settings"),
		PCGWTitleExcludesJSON:   settings[store.AdminSettingPCGWTitleExcludes],
		PCGWPathExcludesJSON:    settings[store.AdminSettingPCGWPathExcludes],
		PCGWSyncSource:          store.PCGWSyncSourceFromSettings(settings),
		PCGWBundleCron:          store.PCGWBundleCronFromSettings(settings),
		PCGWBundleURL:           store.PCGWBundleURLFromSettings(settings),
		PCGWBundleIncrementalFB: store.PCGWBundleIncrementalFallbackFromSettings(settings),
	}
	if data.PCGWPathExcludesJSON == "" {
		data.PCGWPathExcludesJSON = store.DefaultPCGWPathExcludesJSON
	}
	if data.PCGWTitleExcludesJSON == "" {
		data.PCGWTitleExcludesJSON = "[]"
	}
	auto := settings[store.AdminSettingPCGWAutoRunFirstStart]
	data.AutoRunFirstStart = auto == "true" || auto == "1"
	data.LegacyPushProtection = store.LegacyPushProtectionFromSettings(settings)
	data.BackupEnabled = job.BackupEnabled(settings)
	data.BackupCron = job.BackupCronExpr(settings)
	backupCfg := job.BackupConfigFrom(settings, h.store.DatabasePath())
	data.BackupKeep = backupCfg.Keep
	data.BackupIncludeCovers = backupCfg.IncludeCovers
	_, data.BackupDirEnv = os.LookupEnv("GSBS_BACKUP_DIR")
	if h.jobRunner != nil {
		data.BackupRunning = h.jobRunner.IsRunning("backup")
	}
	if runs, err := h.store.ListJobRuns(ctx, "backup", 1); err == nil && len(runs) > 0 {
		data.BackupLastRun = &runs[0]
	}
	data.NotifyWebhookURL = settings[store.AdminSettingNotifyWebhookURL]
	data.NotifyDiscordURL = settings[store.AdminSettingNotifyDiscordURL]
	data.NotifyNtfyURL = settings[store.AdminSettingNotifyNtfyURL]
	data.NotifyStaleDays = settings[store.AdminSettingNotifyStaleDays]
	if data.NotifyStaleDays == "" {
		data.NotifyStaleDays = "14"
	}
	data.NotifyEventTypes = notify.AllEvents
	enabled := notify.ParseEventFilter(settings[store.AdminSettingNotifyEvents])
	data.NotifyEventsChecked = make(map[string]bool, len(notify.AllEvents))
	for _, ev := range notify.AllEvents {
		data.NotifyEventsChecked[ev] = enabled == nil || enabled[ev]
	}
	data.RetentionOverridesJSON = settings[store.AdminSettingRetentionOverrides]
	if strings.TrimSpace(data.RetentionOverridesJSON) == "" {
		data.RetentionOverridesJSON = "{}"
	}

	if _, ok := os.LookupEnv(store.EnvPCGWSyncSource); ok {
		data.PCGWSyncSourceEnvOverride = true
	}
	if _, ok := os.LookupEnv(store.EnvPCGWBundleCron); ok {
		data.PCGWBundleCronEnvOverride = true
	}

	if h.pcgwCron != nil {
		view := h.pcgwCron.View(ctx)
		data.PCGWCron = view.Expr
		data.PCGWCronSource = view.Source
		data.PCGWCronDisabled = view.Disabled
		data.PCGWCronEnvOverride = view.EnvOverride
		if !view.NextRun.IsZero() {
			data.PCGWCronNextRun = view.NextRun.Format("Mon, Jan 2 2006 15:04 MST")
		}
		if !view.BundleNext.IsZero() {
			data.PCGWBundleCronNextRun = view.BundleNext.Format("Mon, Jan 2 2006 15:04 MST")
		}
	} else {
		data.PCGWCron = store.PCGWCronFromSettings(settings)
		if v, ok := os.LookupEnv("GSBS_PCGW_CRON"); ok {
			data.PCGWCronEnvOverride = true
			data.PCGWCron = v
			data.PCGWCronDisabled = v == ""
			data.PCGWCronSource = "env"
		}
	}

	data.CoverCacheCount = h.coverCacheCount()
	data.CoverRoot = h.coverRoot
	data.CoversCleared = r.URL.Query().Get("ok") == "covers_cleared"

	data.TLSActive = r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
	data.NativeTLS = strings.TrimSpace(os.Getenv("GSBS_TLS_CERT")) != ""
	h.render(w, "admin_settings.html", data)
}

// handleAdminChooseSource records the first-run choice of save-location source
// (prebuilt bundle vs live PCGW API) from the admin onboarding card and kicks
// off the matching initial sync. The card disappears once a source is set.
func (h *WebHandler) handleAdminChooseSource(w http.ResponseWriter, r *http.Request) {
	if !ValidateCSRF(r, h.secret) {
		http.Error(w, "Invalid security token.", http.StatusBadRequest)
		return
	}
	if _, _, ok := h.requireAdmin(w, r); !ok {
		return
	}
	if _, pinned := os.LookupEnv(store.EnvPCGWSyncSource); pinned {
		Redirect(w, r, "/admin")
		return
	}
	source := normalizeSyncSourceForm(r.FormValue("source"))
	if err := h.store.SetAdminSetting(r.Context(), store.AdminSettingPCGWSyncSource, source); err != nil {
		logx.Logger().Error().Err(err).Msg("admin choose-source save")
		Redirect(w, r, "/admin?error=save_failed")
		return
	}
	// Apply the new source to the cron schedule (bundle fetch vs. none).
	if h.pcgwCron != nil {
		if err := h.pcgwCron.Reschedule(r.Context()); err != nil {
			logx.Logger().Error().Err(err).Msg("admin choose-source reschedule")
		}
	}
	// Seed the local mirror from the prebuilt S3 bundle for BOTH modes — this
	// avoids an initial multi-day PCGW crawl and keeps API load off PCGW. In S3
	// mode the bundle is then refreshed on the bundle cron; in manual mode the
	// admin triggers any further API syncs by hand. A best-effort fetch that fails
	// (unpublished/unreachable bundle) falls back to an API sync automatically.
	if h.jobRunner != nil {
		_, _ = h.jobRunner.TryRunPCGWBundleFetch(context.Background(), true)
	}
	Redirect(w, r, "/admin?source_set=1")
}

func (h *WebHandler) handleAdminSettingsSave(w http.ResponseWriter, r *http.Request) {
	if !ValidateCSRF(r, h.secret) {
		http.Error(w, "Invalid security token.", http.StatusBadRequest)
		return
	}
	userID, username, ok := h.requireAdmin(w, r)
	if !ok {
		return
	}
	ctx := r.Context()

	// The direct-API schedule is retired and no longer on the form; only
	// touch the stored value when an (old) form still posts it.
	cronExpr := strings.TrimSpace(r.FormValue("pcgw_cron"))
	envCronOverride := false
	if _, ok := os.LookupEnv("GSBS_PCGW_CRON"); ok {
		envCronOverride = true
	} else if _, posted := r.PostForm["pcgw_cron"]; posted {
		if cronExpr != "" {
			if _, err := cron.ParseStandard(cronExpr); err != nil {
				Redirect(w, r, "/admin/settings?error=invalid_cron")
				return
			}
		}
		if err := h.store.SetAdminSetting(ctx, store.AdminSettingPCGWCron, cronExpr); err != nil {
			logx.Logger().Error().Err(err).Msg("admin settings save pcgw_cron")
			Redirect(w, r, "/admin/settings?error=save_failed")
			return
		}
	}
	_ = envCronOverride

	seedFromBundle := false
	if _, ok := os.LookupEnv(store.EnvPCGWSyncSource); !ok {
		syncSource := normalizeSyncSourceForm(r.FormValue("pcgw_sync_source"))
		if err := h.store.SetAdminSetting(ctx, store.AdminSettingPCGWSyncSource, syncSource); err != nil {
			Redirect(w, r, "/admin/settings?error=save_failed")
			return
		}
	}

	if _, ok := os.LookupEnv(store.EnvPCGWBundleCron); !ok {
		bundleCron := strings.TrimSpace(r.FormValue("pcgw_bundle_cron"))
		if bundleCron != "" {
			if _, err := cron.ParseStandard(bundleCron); err != nil {
				Redirect(w, r, "/admin/settings?error=invalid_bundle_cron")
				return
			}
		}
		if err := h.store.SetAdminSetting(ctx, store.AdminSettingPCGWBundleCron, bundleCron); err != nil {
			Redirect(w, r, "/admin/settings?error=save_failed")
			return
		}
	}

	bundleURL := strings.TrimSpace(r.FormValue("pcgw_bundle_url"))
	if bundleURL != "" {
		if err := h.store.SetAdminSetting(ctx, store.AdminSettingPCGWBundleURL, bundleURL); err != nil {
			Redirect(w, r, "/admin/settings?error=save_failed")
			return
		}
	}
	incFB := "false"
	if r.FormValue("pcgw_bundle_incremental_fallback") == "1" {
		incFB = "true"
	}
	if err := h.store.SetAdminSetting(ctx, store.AdminSettingPCGWBundleIncrementalFB, incFB); err != nil {
		Redirect(w, r, "/admin/settings?error=save_failed")
		return
	}

	titleJSON := strings.TrimSpace(r.FormValue("pcgw_title_excludes"))
	if titleJSON == "" {
		titleJSON = "[]"
	}
	if !json.Valid([]byte(titleJSON)) {
		Redirect(w, r, "/admin/settings?error=invalid_title_excludes")
		return
	}
	pathJSON := strings.TrimSpace(r.FormValue("pcgw_path_excludes"))
	if pathJSON == "" {
		pathJSON = store.DefaultPCGWPathExcludesJSON
	}
	if !json.Valid([]byte(pathJSON)) {
		Redirect(w, r, "/admin/settings?error=invalid_path_excludes")
		return
	}

	autoRun := r.FormValue("pcgw_auto_run_on_first_start") == "1"

	if err := h.store.SetAdminSetting(ctx, store.AdminSettingPCGWTitleExcludes, titleJSON); err != nil {
		Redirect(w, r, "/admin/settings?error=save_failed")
		return
	}
	if err := h.store.SetAdminSetting(ctx, store.AdminSettingPCGWPathExcludes, pathJSON); err != nil {
		Redirect(w, r, "/admin/settings?error=save_failed")
		return
	}
	autoVal := "false"
	if autoRun {
		autoVal = "true"
	}
	if err := h.store.SetAdminSetting(ctx, store.AdminSettingPCGWAutoRunFirstStart, autoVal); err != nil {
		Redirect(w, r, "/admin/settings?error=save_failed")
		return
	}
	legacyGuardVal := "false"
	if r.FormValue("legacy_push_protection") == "1" {
		legacyGuardVal = "true"
	}
	if err := h.store.SetAdminSetting(ctx, store.AdminSettingLegacyPushProtection, legacyGuardVal); err != nil {
		Redirect(w, r, "/admin/settings?error=save_failed")
		return
	}
	backupEnabledVal := "false"
	if r.FormValue("backup_enabled") == "1" {
		backupEnabledVal = "true"
	}
	backupCoversVal := "false"
	if r.FormValue("backup_include_covers") == "1" {
		backupCoversVal = "true"
	}
	backupKeep := strings.TrimSpace(r.FormValue("backup_keep"))
	if backupKeep != "" {
		if n, convErr := strconv.Atoi(backupKeep); convErr != nil || n < 1 || n > 365 {
			Redirect(w, r, "/admin/settings?error=invalid_backup_keep")
			return
		}
	}
	backupCron := strings.TrimSpace(r.FormValue("backup_cron"))
	if backupCron != "" {
		// Validate like pcgw_cron/pcgw_bundle_cron: a typo'd expression stored
		// raw is only discovered at schedule time, silently stopping backups.
		if _, cronErr := cron.ParseStandard(backupCron); cronErr != nil {
			Redirect(w, r, "/admin/settings?error=invalid_backup_cron")
			return
		}
	}
	for key, val := range map[string]string{
		job.SettingBackupEnabled:       backupEnabledVal,
		job.SettingBackupCron:          backupCron,
		job.SettingBackupKeep:          backupKeep,
		job.SettingBackupIncludeCovers: backupCoversVal,
	} {
		if err := h.store.SetAdminSetting(ctx, key, val); err != nil {
			Redirect(w, r, "/admin/settings?error=save_failed")
			return
		}
	}
	var enabledEvents []string
	for _, ev := range notify.AllEvents {
		if r.FormValue("notify_event_"+ev) == "1" {
			enabledEvents = append(enabledEvents, ev)
		}
	}
	eventsJSON := ""
	if len(enabledEvents) > 0 && len(enabledEvents) < len(notify.AllEvents) {
		if b, jerr := json.Marshal(enabledEvents); jerr == nil {
			eventsJSON = string(b)
		}
	}
	staleDays := strings.TrimSpace(r.FormValue("notify_stale_days"))
	if staleDays != "" {
		if n, convErr := strconv.Atoi(staleDays); convErr != nil || n < 0 || n > 3650 {
			Redirect(w, r, "/admin/settings?error=invalid_stale_days")
			return
		}
	}
	for key, val := range map[string]string{
		store.AdminSettingNotifyWebhookURL: strings.TrimSpace(r.FormValue("notify_webhook_url")),
		store.AdminSettingNotifyDiscordURL: strings.TrimSpace(r.FormValue("notify_discord_url")),
		store.AdminSettingNotifyNtfyURL:    strings.TrimSpace(r.FormValue("notify_ntfy_url")),
		store.AdminSettingNotifyEvents:     eventsJSON,
		store.AdminSettingNotifyStaleDays:  staleDays,
	} {
		if err := h.store.SetAdminSetting(ctx, key, val); err != nil {
			Redirect(w, r, "/admin/settings?error=save_failed")
			return
		}
	}
	retOverrides := strings.TrimSpace(r.FormValue("retention_overrides"))
	if retOverrides != "" && retOverrides != "{}" {
		var m map[string]int
		if err := json.Unmarshal([]byte(retOverrides), &m); err != nil {
			Redirect(w, r, "/admin/settings?error=invalid_retention_overrides")
			return
		}
		for _, n := range m {
			if n < 1 || n > 50 {
				Redirect(w, r, "/admin/settings?error=invalid_retention_overrides")
				return
			}
		}
	} else {
		retOverrides = ""
	}
	if err := h.store.SetAdminSetting(ctx, store.AdminSettingRetentionOverrides, retOverrides); err != nil {
		Redirect(w, r, "/admin/settings?error=save_failed")
		return
	}

	if h.pcgwCron != nil {
		if err := h.pcgwCron.Reschedule(ctx); err != nil {
			logx.Logger().Error().Err(err).Msg("admin settings reschedule pcgw cron")
			Redirect(w, r, "/admin/settings?error=cron_reschedule_failed")
			return
		}
	}

	// Seed once from the S3 bundle when the operator just switched into manual
	// mode (best-effort, background). See handleAdminChooseSource for rationale.
	if seedFromBundle && h.jobRunner != nil {
		_, _ = h.jobRunner.TryRunPCGWBundleFetch(context.Background(), true)
	}

	h.appendAuditBroadcast(ctx, userID, username, "admin_settings_save", "", "")
	Redirect(w, r, "/admin/settings?saved=1")
}

// normalizeSyncSourceForm maps a sync-source form value to its canonical stored
// form. Every value resolves to the S3 bundle source: the direct-API mode is
// retired (PCGamingWiki denies Cargo queries to anonymous users), so a form
// that still posts "api" — a stale tab, a scripted client — must not be able to
// put the install back into a mode that cannot work.
func normalizeSyncSourceForm(string) string {
	return store.PCGWSyncSourceS3
}
