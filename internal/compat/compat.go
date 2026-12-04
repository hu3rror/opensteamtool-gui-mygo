package compat

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"opensteamtool-gui-mygo/internal/app"
	"opensteamtool-gui-mygo/internal/rt"
	"opensteamtool-gui-mygo/internal/source"
)

const Budget = 2500 * time.Millisecond

type Host interface {
	IsFile(path string) bool
	ReadFile(path string) ([]byte, error)
	MkdirAll(path string) error
	WriteFile(path string, data []byte) error
	Rename(from string, to string) error
	Fetch(url string, timeout time.Duration) (rt.Response, error)
}

type Target int

const (
	SteamclientPattern Target = iota
	SteamuiPattern
	SteamclientIpc
)

var targets = []Target{SteamclientPattern, SteamuiPattern, SteamclientIpc}

func (t Target) dll() string {
	if t == SteamuiPattern {
		return "steamui.dll"
	}
	return "steamclient64.dll"
}

func (t Target) kind() string {
	if t == SteamclientIpc {
		return "IPC"
	}
	return "Pattern"
}

func (t Target) channel() string {
	if t == SteamclientIpc {
		return "ipc"
	}
	return "pattern"
}

func (t Target) component() string {
	if t == SteamuiPattern {
		return "steamui"
	}
	return "steamclient"
}

func (t Target) key() string {
	switch t {
	case SteamuiPattern:
		return "steamui_pattern"
	case SteamclientIpc:
		return "steamclient_ipc"
	}
	return "steamclient_pattern"
}

type Mirror struct {
	Repository   string
	Ref          string
	ChannelIsRef bool
}

func ForSource(s source.Source) Mirror {
	switch source.OrDefault(s).Key {
	case source.KeyCommunity:
		return Mirror{Repository: "huanyuejue/steam-monitor", Ref: "main"}
	case source.KeyBetterSteamTools:
		return Mirror{Repository: "madoiscool/steam-monitor", ChannelIsRef: true}
	}
	return Mirror{Repository: "OpenSteam001/steam-monitor", ChannelIsRef: true}
}

func (m Mirror) ref(target Target) string {
	if m.ChannelIsRef {
		return target.channel()
	}
	return m.Ref
}

func (m Mirror) path(target Target, sha string) string {
	if m.ChannelIsRef {
		return target.component() + "/" + sha + ".toml"
	}
	return target.channel() + "/" + target.component() + "/" + sha + ".toml"
}

func (m Mirror) urls(target Target, sha string) []string {
	ref := m.ref(target)
	path := m.path(target, sha)
	return []string{
		"https://raw.githubusercontent.com/" + m.Repository + "/" + ref + "/" + path,
		"https://fast.jsdelivr.net/gh/" + m.Repository + "@" + ref + "/" + path,
	}
}

func (m Mirror) verifiedKey(target Target) string {
	return m.Repository + "/" + target.key()
}

func CoreFiles() []string {
	seen := map[string]bool{}
	files := make([]string, 0, len(targets))
	for _, target := range targets {
		dll := target.dll()
		if seen[dll] {
			continue
		}
		seen[dll] = true
		files = append(files, dll)
	}
	return files
}

type Verdict int

const (
	Unasked Verdict = iota
	Published
	Absent
	Unreachable
)

type Probe struct {
	Target   Target
	Sha      string
	Verdict  Verdict
	Cached   bool
	Proof    string
	Verified bool
}

type Report struct {
	Probes []Probe
	Err    error
}

type Failure int

const (
	NetworkFailure Failure = iota
	LocalFailure
)

type Error struct {
	Failure Failure
	Err     error
}

func (e *Error) Error() string { return e.Err.Error() }

func (e *Error) Unwrap() error { return e.Err }

func Category(err error) app.Result {
	var failure *Error
	if errors.As(err, &failure) && failure.Failure == LocalFailure {
		return app.LocalIOFailed
	}
	return app.NetworkFailed
}

func Probes(host Host, mirror Mirror, steamDir string, toolDir string, now func() time.Time) Report {
	if now == nil {
		now = time.Now
	}
	report := Report{Probes: make([]Probe, 0, len(targets))}
	fingerprints := map[string]string{}
	for _, name := range CoreFiles() {
		sha, err := fingerprint(host, filepath.Join(steamDir, name))
		if err != nil && report.Err == nil {
			report.Err = err
		}
		fingerprints[name] = sha
	}
	verified := readVerified(host, toolDir)
	deadline := now().Add(Budget)
	for _, target := range targets {
		probe := Probe{Target: target, Sha: fingerprints[target.dll()]}
		if probe.Sha != "" {
			path := cachePath(steamDir, target, probe.Sha)
			probe.Cached, probe.Proof = cacheProof(host, path)
			probe.Verified = probe.Cached && verified[mirror.verifiedKey(target)] == proofOf(probe.Sha, probe.Proof)
			probe.Verdict = ask(host, mirror, target, probe.Sha, deadline, now)
		}
		report.Probes = append(report.Probes, probe)
	}
	return report
}

func Prewarm(host Host, mirror Mirror, steamDir string, toolDir string, probes []Probe) ([]Probe, error) {
	verified := readVerified(host, toolDir)
	done := make([]Probe, len(probes))
	copy(done, probes)
	dirty := false
	for i, probe := range done {
		if settled(probe) {
			continue
		}
		sha, err := fingerprint(host, filepath.Join(steamDir, probe.Target.dll()))
		if err != nil || sha != probe.Sha {
			continue
		}
		proof, err := cache(host, mirror, steamDir, probe.Target, probe.Sha, verified)
		if err != nil {
			return done, err
		}
		done[i].Cached = true
		done[i].Proof = proof
		done[i].Verified = true
		dirty = true
	}
	if !dirty {
		return done, nil
	}
	return done, writeVerified(host, toolDir, verified)
}

func fingerprint(host Host, path string) (string, error) {
	data, err := host.ReadFile(path)
	if err != nil {
		if !host.IsFile(path) {
			return "", nil
		}
		return "", &Error{Failure: LocalFailure, Err: err}
	}
	return digest(data), nil
}

func ask(host Host, mirror Mirror, target Target, sha string, deadline time.Time, now func() time.Time) Verdict {
	absent := false
	for _, url := range mirror.urls(target, sha) {
		left := deadline.Sub(now())
		if left <= 0 {
			break
		}
		response, err := host.Fetch(url, left)
		if err != nil {
			continue
		}
		switch response.Status {
		case 200:
			return Published
		case 404:
			absent = true
		}
	}
	if absent {
		return Absent
	}
	return Unreachable
}

func fetchBody(host Host, mirror Mirror, target Target, sha string) ([]byte, error) {
	for _, url := range mirror.urls(target, sha) {
		response, err := host.Fetch(url, Budget)
		if err != nil {
			continue
		}
		if response.Status == 200 {
			return response.Body, nil
		}
	}
	return nil, &Error{Failure: NetworkFailure, Err: errors.New("no mirror published the signature")}
}

func cache(host Host, mirror Mirror, steamDir string, target Target, sha string, valid map[string]string) (string, error) {
	body, err := fetchBody(host, mirror, target, sha)
	if err != nil {
		return "", err
	}
	if err := writeCache(host, steamDir, target, sha, body); err != nil {
		return "", err
	}
	proof := digest(body)
	valid[mirror.verifiedKey(target)] = proofOf(sha, proof)
	return proof, nil
}

// Ensure makes <Steam>/opensteamtool hold this mirror's documents for the build at
// rest, so the payload reads them on its next start. Mirrors publish different
// documents for one fingerprint, and the payload keys its cache by fingerprint
// alone, so what is on disk has to be rewritten when the source changes.
func Ensure(host Host, mirror Mirror, steamDir string, toolDir string) error {
	valid := readVerified(host, toolDir)
	stored := false
	var first error
	for _, target := range targets {
		sha, err := fingerprint(host, filepath.Join(steamDir, target.dll()))
		if err != nil {
			if first == nil {
				first = err
			}
			continue
		}
		cached, proof := cacheProof(host, cachePath(steamDir, target, sha))
		if sha == "" || (cached && valid[mirror.verifiedKey(target)] == proofOf(sha, proof)) {
			continue
		}
		if _, err := cache(host, mirror, steamDir, target, sha, valid); err != nil {
			if first == nil {
				first = err
			}
			continue
		}
		stored = true
	}
	if stored {
		if err := writeVerified(host, toolDir, valid); err != nil && first == nil {
			first = err
		}
	}
	return first
}
func cacheProof(host Host, path string) (bool, string) {
	data, err := host.ReadFile(path)
	if err != nil {
		return false, ""
	}
	return signatureDocument(data), digest(data)
}

func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func proofOf(sha string, proof string) string {
	if proof == "" {
		return ""
	}
	return sha + ":" + proof
}

func signatureDocument(data []byte) bool {
	section, entry := false, false
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if len(line) > 2 && strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = true
		}
		if name, value, ok := strings.Cut(line, "="); ok && strings.TrimSpace(name) != "" && quotedValue(value) {
			entry = true
		}
	}
	return section && entry
}

func quotedValue(value string) bool {
	value = strings.TrimSpace(value)
	return len(value) >= 2 && strings.HasPrefix(value, `"`) && strings.Contains(value[1:], `"`)
}

func cachePath(steamDir string, target Target, sha string) string {
	return filepath.Join(steamDir, "opensteamtool", target.channel(), target.component(), sha+".toml")
}

func VerifiedPath(toolDir string) string {
	return filepath.Join(toolDir, "cache", "verified.toml")
}

func readVerified(host Host, toolDir string) map[string]string {
	entries := map[string]string{}
	data, err := host.ReadFile(VerifiedPath(toolDir))
	if err != nil {
		return entries
	}
	for _, line := range strings.Split(string(data), "\n") {
		name, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		entries[strings.TrimSpace(name)] = strings.Trim(strings.TrimSpace(value), `"`)
	}
	return entries
}

func writeVerified(host Host, toolDir string, entries map[string]string) error {
	text := "[verified]\n"
	for _, name := range slices.Sorted(maps.Keys(entries)) {
		text += name + " = \"" + entries[name] + "\"\n"
	}
	path := VerifiedPath(toolDir)
	if err := host.MkdirAll(filepath.Dir(path)); err != nil {
		return &Error{Failure: LocalFailure, Err: err}
	}
	if err := host.WriteFile(path, []byte(text)); err != nil {
		return &Error{Failure: LocalFailure, Err: err}
	}
	return nil
}

func writeCache(host Host, steamDir string, target Target, sha string, body []byte) error {
	path := cachePath(steamDir, target, sha)
	if err := host.MkdirAll(filepath.Dir(path)); err != nil {
		return &Error{Failure: LocalFailure, Err: err}
	}
	part := path + ".part"
	if err := host.WriteFile(part, body); err != nil {
		return &Error{Failure: LocalFailure, Err: err}
	}
	if err := host.Rename(part, path); err != nil {
		return &Error{Failure: LocalFailure, Err: err}
	}
	return nil
}

type Job struct {
	Epoch  int
	Path   string
	Mirror Mirror
}

type Snapshot struct {
	Health     app.Health
	Components []app.Component
	Prewarming bool
	Ready      bool
	Failure    app.Result
}

type Round struct {
	epoch    int
	path     string
	mirror   Mirror
	report   Report
	answered bool

	prewarming bool
	manual     bool
	ready      bool
	failure    app.Result
}

func NewRound() *Round {
	return &Round{}
}

func (r *Round) Start(path string, mirror Mirror) Job {
	r.path = path
	r.mirror = mirror
	r.epoch++
	r.report = Report{}
	r.answered = false
	r.prewarming = false
	r.ready = false
	r.failure = app.NoResult
	return Job{Epoch: r.epoch, Path: path, Mirror: mirror}
}

func (r *Round) Accept(job Job, report Report) bool {
	if job.Epoch != r.epoch {
		return false
	}
	r.path = job.Path
	r.report = report
	r.answered = true
	return true
}

func (r *Round) Snapshot() Snapshot {
	snapshot := Snapshot{Health: app.HealthChecking, Prewarming: r.prewarming, Ready: r.ready, Failure: r.failure}
	if !r.answered {
		return snapshot
	}
	snapshot.Health = healthOf(r.report)
	snapshot.Components = componentsOf(r.report)
	return snapshot
}

func (r *Round) BeginPrewarm(manual bool) (Job, []Probe, bool) {
	if !r.answered || r.prewarming {
		return Job{}, nil, false
	}
	probes := []Probe{}
	for _, probe := range r.report.Probes {
		if settled(probe) {
			continue
		}
		probes = append(probes, probe)
	}
	if len(probes) == 0 {
		return Job{}, nil, false
	}
	r.prewarming = true
	r.manual = manual
	r.ready = false
	r.failure = app.NoResult
	return Job{Epoch: r.epoch, Path: r.path, Mirror: r.mirror}, probes, true
}

func (r *Round) Prewarmed(job Job, err error, done []Probe) bool {
	if job.Epoch != r.epoch || !r.prewarming {
		return false
	}
	r.prewarming = false
	r.ready = err == nil
	r.failure = app.NoResult
	if err != nil && r.manual {
		r.failure = Category(err)
	}
	for _, probe := range done {
		for i := range r.report.Probes {
			if r.report.Probes[i].Target == probe.Target {
				r.report.Probes[i].Cached = probe.Cached
				r.report.Probes[i].Verified = probe.Verified
			}
		}
	}
	return true
}

var healthRanks = map[app.Health]int{
	app.HealthCompatibleCached:   0,
	app.HealthAdaptedNotCached:   1,
	app.HealthOfflineReady:       2,
	app.HealthNetworkUnavailable: 3,
	app.HealthNotAdapted:         4,
	app.HealthMissing:            5,
}

func healthOf(report Report) app.Health {
	worst := app.HealthCompatibleCached
	for _, probe := range report.Probes {
		if health := probeHealth(probe); healthRanks[health] > healthRanks[worst] {
			worst = health
		}
	}
	return worst
}

func settled(probe Probe) bool {
	return probe.Sha == "" || (probe.Cached && probe.Verified) || probe.Verdict == Absent
}

func probeHealth(probe Probe) app.Health {
	upstream := probe.Verdict == Published || probe.Verified
	switch {
	case probe.Sha == "":
		return app.HealthMissing
	case probe.Verdict == Absent:
		return app.HealthNotAdapted
	case probe.Cached && probe.Verified:
		return app.HealthCompatibleCached
	case upstream:
		return app.HealthAdaptedNotCached
	case probe.Cached:
		return app.HealthOfflineReady
	}
	return app.HealthNetworkUnavailable
}

func componentsOf(report Report) []app.Component {
	components := make([]app.Component, 0, len(report.Probes))
	for _, probe := range report.Probes {
		components = append(components, app.Component{
			DLL:         probe.Target.dll(),
			Kind:        probe.Target.kind(),
			Fingerprint: head(probe.Sha),
			Health:      probeHealth(probe),
		})
	}
	return components
}

func head(sha string) string {
	if len(sha) > 12 {
		return sha[:12]
	}
	return sha
}
