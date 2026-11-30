package pool

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"sort"
	"strings"
	"sync"
	"time"

	"loomy-gateway/internal/db"
	"loomy-gateway/internal/loomy"
	"loomy-gateway/internal/notify"
)

var (
	ErrNoAvailableAccount = errors.New("账号池中没有可用账号，请先在管理后台添加或导入 Loomy 账号")
)

type PoolSummary struct {
	TotalAccounts     int      `json:"total_accounts"`
	UsableAccounts    int      `json:"usable_accounts"`
	CooldownAccounts  int      `json:"cooldown_accounts"`
	CircuitBroken     int      `json:"circuit_broken_accounts"`
	DisabledAccounts  int      `json:"disabled_accounts"`
	InvalidSession    int      `json:"invalid_session_accounts"`
	ZeroQuotaAccounts int      `json:"zero_quota_accounts"`
	ExpiringSoon      int      `json:"expiring_soon_accounts"`
	TotalAvailable    int64    `json:"total_points"`
	TotalBalance      int64    `json:"total_balance"`
	TotalDailyBalance int64    `json:"total_daily_balance"`
	TotalPointsUsed   int64    `json:"total_points_used"`
	TotalRequests     int64    `json:"total_requests"`
	Strategy          string   `json:"strategy"`
	Groups            []string `json:"groups"`
}

type Manager struct {
	store   *db.Store
	alerter *notify.Alerter

	mu       sync.RWMutex
	settings db.RuntimeSettings
	accounts []*db.Account
	mappings map[string]string // lowercase source -> target
	prompts  []db.ModelPrompt
	rrIndex  int
	models   []map[string]any

	accClient *loomy.AccountClient
	gateway   *loomy.ModelGateway

	stopCh chan struct{}
	wg     sync.WaitGroup
}

func NewManager(store *db.Store) (*Manager, error) {
	st, err := store.GetRuntimeSettings()
	if err != nil {
		return nil, err
	}
	accs, err := store.ListAccounts()
	if err != nil {
		return nil, err
	}
	maps, err := store.ListModelMappings()
	if err != nil {
		return nil, err
	}
	prompts, err := store.ListModelPrompts()
	if err != nil {
		return nil, err
	}
	m := &Manager{
		store:    store,
		alerter:  notify.NewAlerter(),
		settings: st,
		accounts: accs,
		mappings: buildMappingMap(maps),
		prompts:  prompts,
		models:   loomy.FallbackModels(),
		stopCh:   make(chan struct{}),
	}
	m.rebuildClientsLocked()
	return m, nil
}

func buildMappingMap(list []db.ModelMapping) map[string]string {
	out := make(map[string]string, len(list))
	for _, item := range list {
		if item.Enabled && item.SourceModel != "" && item.TargetModel != "" {
			out[strings.ToLower(strings.TrimSpace(item.SourceModel))] = strings.TrimSpace(item.TargetModel)
		}
	}
	return out
}

func (m *Manager) ReloadModelMappings() error {
	list, err := m.store.ListModelMappings()
	if err != nil {
		return err
	}
	m.mu.Lock()
	m.mappings = buildMappingMap(list)
	m.mu.Unlock()
	return nil
}

func (m *Manager) Alerter() *notify.Alerter {
	return m.alerter
}

func (m *Manager) rebuildClientsLocked() {
	st := m.settings
	m.accClient = loomy.NewAccountClient(
		st.AccountBase,
		st.AccountAppID,
		loomy.DefaultAccessKeyID,
		loomy.DefaultAccessKeySecret,
		st.IdentityMode,
		st.Proxy,
	)
	m.gateway = loomy.NewModelGateway(
		st.Upstream,
		st.LoomyVersion,
		st.TimeoutSeconds,
		st.Proxy,
	)
}

func (m *Manager) Settings() db.RuntimeSettings {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.settings
}

func (m *Manager) GatewayClient() *loomy.ModelGateway {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.gateway
}

func (m *Manager) AccountClientFor(proxyOverride string) *loomy.AccountClient {
	st := m.Settings()
	p := strings.TrimSpace(proxyOverride)
	if p == "" {
		p = st.Proxy
	}
	return loomy.NewAccountClient(
		st.AccountBase,
		st.AccountAppID,
		loomy.DefaultAccessKeyID,
		loomy.DefaultAccessKeySecret,
		st.IdentityMode,
		p,
	)
}

func (m *Manager) AccountClient() *loomy.AccountClient {
	return m.AccountClientFor("")
}

func (m *Manager) UpdateSettings(st db.RuntimeSettings) (db.RuntimeSettings, error) {
	saved, err := m.store.SaveRuntimeSettings(st)
	if err != nil {
		return saved, err
	}
	m.mu.Lock()
	m.settings = saved
	m.rebuildClientsLocked()
	m.mu.Unlock()
	return saved, nil
}

func (m *Manager) Start() {
	m.wg.Add(1)
	go m.bootstrapAndMaintain()
}

func (m *Manager) Stop() {
	close(m.stopCh)
	m.wg.Wait()
}

func (m *Manager) bootstrapAndMaintain() {
	defer m.wg.Done()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	m.bootstrap(ctx)
	cancel()

	for {
		st := m.Settings()
		interval := time.Duration(st.QuotaRefreshMinutes) * time.Minute
		if interval < 5*time.Minute {
			interval = 5 * time.Minute
		}
		select {
		case <-m.stopCh:
			return
		case <-time.After(interval):
			tctx, tcancel := context.WithTimeout(context.Background(), 2*time.Minute)
			m.maintainTick(tctx)
			tcancel()
		}
	}
}

func (m *Manager) bootstrap(ctx context.Context) {
	accs := m.cloneList()
	for _, a := range accs {
		if !a.Enabled || a.CircuitBroken {
			continue
		}
		if !a.SessionValid() && a.Phone != "" && a.Password != "" {
			if _, err := m.EnsureSession(ctx, a.ID, false); err != nil {
				log.Printf("[pool] startup login failed for %s: %v", a.Name, err)
			}
		}
		if a.SessionValid() && a.QuotaUpdatedAt == 0 {
			_, _ = m.RefreshQuota(ctx, a.ID)
		}
	}
	_ = m.RefreshModels(ctx)
}

func (m *Manager) maintainTick(ctx context.Context) {
	accs := m.cloneList()
	for _, a := range accs {
		if !a.Enabled || a.CircuitBroken {
			continue
		}
		if a.Phone != "" && a.Password != "" {
			if _, err := m.EnsureSession(ctx, a.ID, false); err != nil {
				log.Printf("[pool] auto-renew failed for %s: %v", a.Name, err)
			}
		}
		_, _ = m.RefreshQuota(ctx, a.ID)
	}
	_ = m.RefreshModels(ctx)
	m.checkHealthAlerts()
	m.store.PurgeExpiredSessions()
	if deleted, err := m.store.PurgeOldLogs(m.Settings().LogRetentionDays); err == nil && deleted > 0 {
		log.Printf("[pool] purged %d expired request logs", deleted)
	}
}

func (m *Manager) checkHealthAlerts() {
	st := m.Settings()
	if !st.AlertEnabled {
		return
	}
	_, sum := m.PublicSnapshot()
	if sum.TotalAccounts == 0 {
		return
	}
	if st.AlertMinUsable > 0 && sum.UsableAccounts < st.AlertMinUsable {
		m.alerter.Notify(st, "pool:low_usable", "Loomy 号池可用账号不足",
			fmt.Sprintf("当前健康可用账号仅剩 %d 个（告警阈值 <%d），总账号 %d，冷却 %d，熔断 %d。",
				sum.UsableAccounts, st.AlertMinUsable, sum.TotalAccounts, sum.CooldownAccounts, sum.CircuitBroken))
	}
	if st.AlertLowPoints > 0 && sum.TotalAvailable < st.AlertLowPoints {
		m.alerter.Notify(st, "pool:low_points", "Loomy 号池总积分不足",
			fmt.Sprintf("当前号池总可用积分 %d（常驻 %d + 每日 %d），已低于告警阈值 %d。",
				sum.TotalAvailable, sum.TotalBalance, sum.TotalDailyBalance, st.AlertLowPoints))
	}
}

// Catalogue returns cached models list, optionally enriched with configured alias models.
func (m *Manager) Catalogue() []map[string]any {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]map[string]any, 0, len(m.models)+len(m.mappings))
	seen := make(map[string]bool, len(m.models))
	for _, item := range m.models {
		out = append(out, item)
		if id, _ := item["id"].(string); id != "" {
			seen[strings.ToLower(id)] = true
		}
	}
	if m.settings.ExposeAliasModels && len(m.mappings) > 0 {
		aliases := make([]string, 0, len(m.mappings))
		for src := range m.mappings {
			aliases = append(aliases, src)
		}
		sort.Strings(aliases)
		for _, src := range aliases {
			if seen[src] {
				continue
			}
			tgt := m.mappings[src]
			out = append(out, map[string]any{
				"id":         src,
				"object":     "model",
				"owned_by":   "loomy-alias",
				"name":       fmt.Sprintf("Alias -> %s", tgt),
				"mapped_to":  tgt,
			})
		}
	}
	return out
}

func (m *Manager) RefreshModels(ctx context.Context) error {
	acc, err := m.Acquire(ctx, "", nil)
	if err != nil {
		return err
	}
	models, err := m.GatewayClient().Models(ctx, acc.Session, acc.ProxyURL)
	if err != nil {
		return err
	}
	if len(models) > 0 {
		m.mu.Lock()
		m.models = models
		m.mu.Unlock()
	}
	return nil
}

// ResolveModel applies prefix stripping and custom model alias mapping.
func (m *Manager) ResolveModel(requested string) (actual string, mapped bool) {
	m.mu.RLock()
	st := m.settings
	name := strings.TrimSpace(requested)
	if name != "" {
		if tgt, ok := m.mappings[strings.ToLower(name)]; ok {
			m.mu.RUnlock()
			return tgt, true
		}
	}
	if st.StripModelPrefix {
		if idx := strings.IndexByte(name, '/'); idx >= 0 {
			name = strings.TrimSpace(name[idx+1:])
		}
	}
	if name != "" {
		if tgt, ok := m.mappings[strings.ToLower(name)]; ok {
			m.mu.RUnlock()
			return tgt, true
		}
	}
	m.mu.RUnlock()
	if name == "" {
		return st.DefaultModel, false
	}
	return name, false
}

func (m *Manager) cloneList() []*db.Account {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]*db.Account, len(m.accounts))
	for i, a := range m.accounts {
		cp := *a
		out[i] = &cp
	}
	return out
}

func (m *Manager) PublicSnapshot() ([]db.AccountPublicView, PoolSummary) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	views := make([]db.AccountPublicView, 0, len(m.accounts))
	sum := PoolSummary{
		TotalAccounts: len(m.accounts),
		Strategy:      m.settings.Strategy,
	}
	groupSet := map[string]bool{"default": true}
	type quotaTriple struct{ avail, bal, daily int64 }
	seen := make(map[string]quotaTriple)

	for _, a := range m.accounts {
		v := a.PublicView()
		views = append(views, v)
		groupSet[v.GroupName] = true
		sum.TotalPointsUsed += a.PointsUsed
		sum.TotalRequests += a.RequestCount

		if !a.Enabled {
			sum.DisabledAccounts++
		} else if a.CircuitBroken {
			sum.CircuitBroken++
		} else if a.InCooldown() {
			sum.CooldownAccounts++
		} else if !a.SessionValid() {
			sum.InvalidSession++
		} else if a.Available != nil && *a.Available <= 0 {
			sum.ZeroQuotaAccounts++
		} else {
			sum.UsableAccounts++
		}

		if a.Enabled && a.SessionValid() {
			if dl := a.DaysLeft(); dl != nil && *dl < float64(m.settings.SessionRenewBeforeDays) {
				sum.ExpiringSoon++
			}
		}

		if a.Enabled && !a.CircuitBroken {
			k := a.UserID
			if k == "" {
				k = a.Name
			}
			cur := seen[k]
			if a.Available != nil && *a.Available > cur.avail {
				cur.avail = *a.Available
			}
			if a.Balance != nil && *a.Balance > cur.bal {
				cur.bal = *a.Balance
			}
			if a.DailyBalance != nil && *a.DailyBalance > cur.daily {
				cur.daily = *a.DailyBalance
			}
			seen[k] = cur
		}
	}

	for _, q := range seen {
		sum.TotalAvailable += q.avail
		sum.TotalBalance += q.bal
		sum.TotalDailyBalance += q.daily
	}
	groups := make([]string, 0, len(groupSet))
	for g := range groupSet {
		groups = append(groups, g)
	}
	sort.Strings(groups)
	sum.Groups = groups
	return views, sum
}

func isUsable(a *db.Account) bool {
	if !a.Enabled || a.CircuitBroken || a.InCooldown() || !a.SessionValid() {
		return false
	}
	if a.Available != nil && *a.Available <= 0 {
		return false
	}
	return true
}

func matchesGroup(a *db.Account, groupName string) bool {
	g := strings.TrimSpace(groupName)
	if g == "" {
		return true
	}
	ag := strings.TrimSpace(a.GroupName)
	if ag == "" {
		ag = "default"
	}
	return strings.EqualFold(ag, g)
}

func (m *Manager) findLocked(id int64) *db.Account {
	for _, a := range m.accounts {
		if a.ID == id {
			return a
		}
	}
	return nil
}

// Acquire picks the best healthy account matching groupName (optional) and ensures valid session.
func (m *Manager) Acquire(ctx context.Context, groupName string, excludeIDs map[int64]bool) (*db.Account, error) {
	m.mu.Lock()
	var candidates []*db.Account
	for _, a := range m.accounts {
		if excludeIDs != nil && excludeIDs[a.ID] {
			continue
		}
		if !matchesGroup(a, groupName) {
			continue
		}
		if isUsable(a) {
			candidates = append(candidates, a)
		}
	}
	if len(candidates) == 0 {
		for _, a := range m.accounts {
			if excludeIDs != nil && excludeIDs[a.ID] {
				continue
			}
			if !matchesGroup(a, groupName) {
				continue
			}
			if a.Enabled && !a.CircuitBroken && !a.InCooldown() && (a.SessionValid() || (a.Phone != "" && a.Password != "")) {
				candidates = append(candidates, a)
			}
		}
	}
	if len(candidates) == 0 {
		m.mu.Unlock()
		return nil, ErrNoAvailableAccount
	}

	// Restrict to highest priority tier first
	maxPri := candidates[0].Priority
	for _, c := range candidates[1:] {
		if c.Priority > maxPri {
			maxPri = c.Priority
		}
	}
	tier := make([]*db.Account, 0, len(candidates))
	for _, c := range candidates {
		if c.Priority == maxPri {
			tier = append(tier, c)
		}
	}

	var picked *db.Account
	switch m.settings.Strategy {
	case "round_robin":
		picked = tier[m.rrIndex%len(tier)]
		m.rrIndex = (m.rrIndex + 1) % len(tier)
	case "lru":
		picked = tier[0]
		for _, c := range tier[1:] {
			if c.LastUsedAt < picked.LastUsedAt {
				picked = c
			}
		}
	default: // balance
		sort.SliceStable(tier, func(i, j int) bool {
			ai := int64(1 << 60)
			if tier[i].Available != nil {
				ai = *tier[i].Available
			}
			aj := int64(1 << 60)
			if tier[j].Available != nil {
				aj = *tier[j].Available
			}
			if ai != aj {
				return ai > aj
			}
			return tier[i].LastUsedAt < tier[j].LastUsedAt
		})
		picked = tier[0]
	}

	pickedID := picked.ID
	picked.LastUsedAt = time.Now().Unix()
	needEnsure := !picked.SessionValid()
	if !needEnsure && picked.Phone != "" && picked.Password != "" {
		if dl := picked.DaysLeft(); dl != nil && *dl < float64(m.settings.SessionRenewBeforeDays) {
			needEnsure = true
		}
	}
	cp := *picked
	m.mu.Unlock()

	if needEnsure {
		return m.EnsureSession(ctx, pickedID, false)
	}
	return &cp, nil
}

func (m *Manager) EnsureSession(ctx context.Context, accountID int64, force bool) (*db.Account, error) {
	m.mu.RLock()
	a := m.findLocked(accountID)
	if a == nil {
		m.mu.RUnlock()
		return nil, errors.New("账号不存在")
	}
	cp := *a
	renewDays := float64(m.settings.SessionRenewBeforeDays)
	m.mu.RUnlock()

	needs := force || !cp.SessionValid()
	if !needs {
		if dl := cp.DaysLeft(); dl != nil && *dl < renewDays {
			needs = true
		}
	}
	if !needs {
		return &cp, nil
	}
	if cp.Phone == "" || cp.Password == "" {
		return nil, fmt.Errorf("账号 %s 缺少手机号或密码，无法自动续期", cp.Name)
	}
	if cp.Identity.IsEmpty() {
		cp.Identity = loomy.NewIdentity(m.Settings().IdentityMode)
	}
	client := m.AccountClientFor(cp.ProxyURL)
	res, err := client.LoginByPassword(ctx, cp.Phone, cp.Password, cp.Identity)
	if err != nil {
		m.mu.Lock()
		if cur := m.findLocked(accountID); cur != nil {
			cur.LastError = err.Error()
			_ = m.store.SaveAccount(cur)
		}
		m.mu.Unlock()
		return nil, err
	}

	now := time.Now().Unix()
	m.mu.Lock()
	defer m.mu.Unlock()
	cur := m.findLocked(accountID)
	if cur == nil {
		return nil, errors.New("账号已被删除")
	}
	cur.Session = res.Session
	if res.UserID != "" {
		cur.UserID = res.UserID
	}
	if cur.Identity.IsEmpty() {
		cur.Identity = cp.Identity
	}
	cur.ObtainedAt = now
	cur.ExpireAt = now + loomy.SessionExpireSeconds
	cur.CooldownUntil = 0
	cur.ConsecutiveFailures = 0
	cur.CircuitBroken = false
	cur.LastError = ""
	if err := m.store.SaveAccount(cur); err != nil {
		return nil, err
	}
	out := *cur
	return &out, nil
}

func (m *Manager) RefreshQuota(ctx context.Context, accountID int64) (*db.Account, error) {
	m.mu.RLock()
	a := m.findLocked(accountID)
	if a == nil {
		m.mu.RUnlock()
		return nil, errors.New("账号不存在")
	}
	session := a.Session
	proxyURL := a.ProxyURL
	gw := m.gateway
	m.mu.RUnlock()

	if session == "" {
		return nil, errors.New("账号尚无有效 Session")
	}
	q, err := gw.Quota(ctx, session, proxyURL)
	if err != nil {
		m.mu.Lock()
		var notifyMsg string
		if cur := m.findLocked(accountID); cur != nil {
			var ue *loomy.UpstreamError
			if errors.As(err, &ue) && (ue.Status == 401 || ue.Status == 403) {
				cur.Session = ""
				cur.ExpireAt = 0
				cur.LastError = fmt.Sprintf("Session 被上游拒绝 (HTTP %d)", ue.Status)
				notifyMsg = fmt.Sprintf("账号 %s 的 Session 已被上游拒绝 (HTTP %d)，请及时续期或更换。", cur.Name, ue.Status)
			} else {
				cur.LastError = "额度查询失败: " + err.Error()
			}
			_ = m.store.SaveAccount(cur)
		}
		st := m.settings
		m.mu.Unlock()
		if notifyMsg != "" {
			m.alerter.Notify(st, fmt.Sprintf("acc:expired:%d", accountID), "Loomy 账号 Session 失效", notifyMsg)
		}
		return nil, err
	}

	now := time.Now().Unix()
	m.mu.Lock()
	defer m.mu.Unlock()
	cur := m.findLocked(accountID)
	if cur == nil {
		return nil, errors.New("账号不存在")
	}
	cur.Balance = q.Balance
	cur.DailyBalance = q.DailyBalance
	cur.Available = q.Available
	cur.QuotaUpdatedAt = now
	cur.LastError = ""
	if err := m.store.SaveAccount(cur); err != nil {
		return nil, err
	}
	out := *cur
	return &out, nil
}

func (m *Manager) GetAccountPointsRecords(ctx context.Context, accountID int64, pageSize int) (*loomy.PointsLedger, error) {
	m.mu.RLock()
	a := m.findLocked(accountID)
	if a == nil {
		m.mu.RUnlock()
		return nil, errors.New("账号不存在")
	}
	session := a.Session
	proxyURL := a.ProxyURL
	gw := m.gateway
	m.mu.RUnlock()
	if session == "" {
		return nil, errors.New("账号无有效 Session")
	}
	ledger, err := gw.PointsRecords(ctx, session, pageSize, proxyURL)
	if err != nil {
		return nil, err
	}
	// Sync latest quota back to DB while we have it
	m.mu.Lock()
	if cur := m.findLocked(accountID); cur != nil {
		cur.Balance = ledger.Balance
		cur.DailyBalance = ledger.DailyBalance
		cur.Available = ledger.AvailableBalance
		cur.QuotaUpdatedAt = time.Now().Unix()
		_ = m.store.SaveAccount(cur)
	}
	m.mu.Unlock()
	return ledger, nil
}

func (m *Manager) RefreshAllQuotas(ctx context.Context) (okCount, failCount int) {
	accs := m.cloneList()
	var wg sync.WaitGroup
	var mu sync.Mutex
	sem := make(chan struct{}, 6)
	for _, a := range accs {
		if !a.Enabled || a.Session == "" {
			continue
		}
		wg.Add(1)
		go func(id int64) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			_, err := m.RefreshQuota(ctx, id)
			mu.Lock()
			if err == nil {
				okCount++
			} else {
				failCount++
			}
			mu.Unlock()
		}(a.ID)
	}
	wg.Wait()
	m.checkHealthAlerts()
	return okCount, failCount
}

func (m *Manager) ReportSuccess(accountID int64, usage loomy.UsageStats) {
	m.mu.Lock()
	cur := m.findLocked(accountID)
	if cur == nil {
		m.mu.Unlock()
		return
	}
	cur.RequestCount++
	cur.LastUsedAt = time.Now().Unix()
	cur.ConsecutiveFailures = 0
	cur.CircuitBroken = false
	if usage.PointsConsumed > 0 {
		cur.PointsUsed += usage.PointsConsumed
		if cur.Available != nil {
			next := *cur.Available - usage.PointsConsumed
			if next < 0 {
				next = 0
			}
			cur.Available = &next
		}
	}
	cur.LastError = ""
	_ = m.store.SaveAccount(cur)
	m.mu.Unlock()
}

func (m *Manager) ReportFailure(accountID int64, status int, reason string) {
	m.mu.Lock()
	cur := m.findLocked(accountID)
	if cur == nil {
		m.mu.Unlock()
		return
	}
	cur.FailureCount++
	cur.ConsecutiveFailures++
	if reason == "" {
		reason = fmt.Sprintf("HTTP %d", status)
	}
	if len(reason) > 250 {
		reason = reason[:250]
	}
	cur.LastError = reason
	if status == 401 || status == 403 {
		cur.Session = ""
		cur.ExpireAt = 0
	}
	cd := int64(m.settings.CooldownSeconds)
	if cd < 10 {
		cd = 300
	}
	cur.CooldownUntil = time.Now().Unix() + cd

	triggeredCB := false
	threshold := m.settings.CircuitBreakerThreshold
	if threshold > 0 && cur.ConsecutiveFailures >= threshold && !cur.CircuitBroken {
		cur.CircuitBroken = true
		triggeredCB = true
	}
	accName := cur.Name
	consec := cur.ConsecutiveFailures
	st := m.settings
	_ = m.store.SaveAccount(cur)
	m.mu.Unlock()

	if triggeredCB {
		m.alerter.Notify(st, fmt.Sprintf("acc:cb:%d", accountID), "Loomy 账号触发连续失败熔断",
			fmt.Sprintf("账号 %s 连续失败 %d 次（最后错误：%s），已自动熔断暂停调度，防止雪崩。", accName, consec, reason))
	}
	m.checkHealthAlerts()
}

// --- CRUD, Batch & Import ---

type AddAccountRequest struct {
	Name       string          `json:"name"`
	Phone      string          `json:"phone"`
	Password   string          `json:"password"`
	Session    string          `json:"session"`
	UserID     string          `json:"userid"`
	Nickname   string          `json:"nickname"`
	GroupName  string          `json:"group_name"`
	Priority   int             `json:"priority"`
	ProxyURL   string          `json:"proxy_url"`
	ExpireAt   int64           `json:"expire_at"`
	Identity   *loomy.Identity `json:"identity"`
	LoginNow   bool            `json:"login_now"`
	CheckQuota bool            `json:"check_quota"`
}

func (m *Manager) AddAccount(ctx context.Context, req AddAccountRequest) (*db.Account, error) {
	name := strings.TrimSpace(req.Name)
	phone := strings.TrimSpace(req.Phone)
	if name == "" {
		if phone != "" {
			name = "loomy-" + phone
		} else if req.UserID != "" {
			name = "loomy-" + req.UserID
		} else {
			return nil, errors.New("请提供账号名称或手机号")
		}
	}
	grp := strings.TrimSpace(req.GroupName)
	if grp == "" {
		grp = "default"
	}

	ident := loomy.NewIdentity(m.Settings().IdentityMode)
	if req.Identity != nil && !req.Identity.IsEmpty() {
		ident = *req.Identity
	}

	now := time.Now().Unix()
	acc := &db.Account{
		Name:      name,
		Phone:     phone,
		UserID:    strings.TrimSpace(req.UserID),
		Nickname:  strings.TrimSpace(req.Nickname),
		Password:  strings.TrimSpace(req.Password),
		Session:   strings.TrimSpace(req.Session),
		Enabled:   true,
		GroupName: grp,
		Priority:  req.Priority,
		ProxyURL:  strings.TrimSpace(req.ProxyURL),
		ExpireAt:  req.ExpireAt,
		Identity:  ident,
	}
	if acc.Session != "" && acc.ExpireAt == 0 {
		acc.ObtainedAt = now
		acc.ExpireAt = now + loomy.SessionExpireSeconds
	}

	if req.LoginNow && acc.Phone != "" && acc.Password != "" && acc.Session == "" {
		res, err := m.AccountClientFor(acc.ProxyURL).LoginByPassword(ctx, acc.Phone, acc.Password, acc.Identity)
		if err != nil {
			return nil, fmt.Errorf("账号登录失败: %w", err)
		}
		acc.Session = res.Session
		if res.UserID != "" {
			acc.UserID = res.UserID
		}
		acc.ObtainedAt = now
		acc.ExpireAt = now + loomy.SessionExpireSeconds
	}

	m.mu.Lock()
	for _, existing := range m.accounts {
		if existing.Name == acc.Name {
			m.mu.Unlock()
			return nil, fmt.Errorf("账号名 %s 已存在", acc.Name)
		}
	}
	if err := m.store.CreateAccount(acc); err != nil {
		m.mu.Unlock()
		return nil, err
	}
	m.accounts = append(m.accounts, acc)
	cp := *acc
	m.mu.Unlock()

	if req.CheckQuota && cp.Session != "" {
		if refreshed, err := m.RefreshQuota(ctx, cp.ID); err == nil {
			return refreshed, nil
		}
	}
	return &cp, nil
}

type UpdateAccountRequest struct {
	Name          *string `json:"name"`
	Phone         *string `json:"phone"`
	Nickname      *string `json:"nickname"`
	GroupName     *string `json:"group_name"`
	Priority      *int    `json:"priority"`
	ProxyURL      *string `json:"proxy_url"`
	Password      *string `json:"password"`
	Session       *string `json:"session"`
	Enabled       *bool   `json:"enabled"`
	ClearCooldown bool    `json:"clear_cooldown"`
	ResetCircuit  bool    `json:"reset_circuit"`
}

func (m *Manager) UpdateAccount(id int64, req UpdateAccountRequest) (*db.Account, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	cur := m.findLocked(id)
	if cur == nil {
		return nil, errors.New("账号不存在")
	}
	if req.Name != nil && strings.TrimSpace(*req.Name) != "" {
		cur.Name = strings.TrimSpace(*req.Name)
	}
	if req.Phone != nil {
		cur.Phone = strings.TrimSpace(*req.Phone)
	}
	if req.Nickname != nil {
		cur.Nickname = strings.TrimSpace(*req.Nickname)
	}
	if req.GroupName != nil {
		g := strings.TrimSpace(*req.GroupName)
		if g == "" {
			g = "default"
		}
		cur.GroupName = g
	}
	if req.Priority != nil {
		cur.Priority = *req.Priority
	}
	if req.ProxyURL != nil {
		cur.ProxyURL = strings.TrimSpace(*req.ProxyURL)
	}
	if req.Password != nil && strings.TrimSpace(*req.Password) != "" {
		cur.Password = strings.TrimSpace(*req.Password)
		cur.Session = ""
		cur.ExpireAt = 0
	}
	if req.Session != nil && strings.TrimSpace(*req.Session) != "" {
		cur.Session = strings.TrimSpace(*req.Session)
		now := time.Now().Unix()
		cur.ObtainedAt = now
		cur.ExpireAt = now + loomy.SessionExpireSeconds
		cur.CooldownUntil = 0
		cur.ConsecutiveFailures = 0
		cur.CircuitBroken = false
		cur.LastError = ""
	}
	if req.Enabled != nil {
		cur.Enabled = *req.Enabled
	}
	if req.ClearCooldown || req.ResetCircuit {
		cur.CooldownUntil = 0
		cur.ConsecutiveFailures = 0
		cur.CircuitBroken = false
		cur.LastError = ""
	}
	if err := m.store.SaveAccount(cur); err != nil {
		return nil, err
	}
	out := *cur
	return &out, nil
}

// BatchAccountAction applies enable/disable/recover/delete/set_group to multiple accounts.
func (m *Manager) BatchAccountAction(ctx context.Context, ids []int64, action string, groupName string) (affected int, err error) {
	if len(ids) == 0 {
		return 0, errors.New("未选择任何账号")
	}
	idSet := make(map[int64]bool, len(ids))
	for _, id := range ids {
		idSet[id] = true
	}

	if action == "refresh_quota" {
		var wg sync.WaitGroup
		var mu sync.Mutex
		sem := make(chan struct{}, 6)
		for id := range idSet {
			wg.Add(1)
			go func(aid int64) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				if _, e := m.RefreshQuota(ctx, aid); e == nil {
					mu.Lock()
					affected++
					mu.Unlock()
				}
			}(id)
		}
		wg.Wait()
		return affected, nil
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	switch action {
	case "enable", "disable", "recover", "set_group":
		for _, a := range m.accounts {
			if !idSet[a.ID] {
				continue
			}
			switch action {
			case "enable":
				a.Enabled = true
			case "disable":
				a.Enabled = false
			case "recover":
				a.CooldownUntil = 0
				a.ConsecutiveFailures = 0
				a.CircuitBroken = false
				a.LastError = ""
			case "set_group":
				g := strings.TrimSpace(groupName)
				if g == "" {
					g = "default"
				}
				a.GroupName = g
			}
			if e := m.store.SaveAccount(a); e == nil {
				affected++
			}
		}
	case "delete":
		kept := m.accounts[:0]
		for _, a := range m.accounts {
			if idSet[a.ID] {
				if e := m.store.DeleteAccount(a.ID); e == nil {
					affected++
					continue
				}
			}
			kept = append(kept, a)
		}
		m.accounts = kept
	default:
		return 0, errors.New("不支持的批量操作: " + action)
	}
	return affected, nil
}

func (m *Manager) DeleteAccount(id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.store.DeleteAccount(id); err != nil {
		return err
	}
	next := m.accounts[:0]
	for _, a := range m.accounts {
		if a.ID != id {
			next = append(next, a)
		}
	}
	m.accounts = next
	return nil
}

func (m *Manager) RebindIdentity(ctx context.Context, id int64) (*db.Account, error) {
	m.mu.Lock()
	cur := m.findLocked(id)
	if cur == nil {
		m.mu.Unlock()
		return nil, errors.New("账号不存在")
	}
	cur.Identity = loomy.NewIdentity(m.settings.IdentityMode)
	hasCreds := cur.Phone != "" && cur.Password != ""
	if err := m.store.SaveAccount(cur); err != nil {
		m.mu.Unlock()
		return nil, err
	}
	cp := *cur
	m.mu.Unlock()

	if hasCreds {
		return m.EnsureSession(ctx, id, true)
	}
	return &cp, nil
}

type ImportedAccountJSON struct {
	Name         string          `json:"name"`
	Phone        string          `json:"phone"`
	LoginID      string          `json:"loginid"`
	Password     string          `json:"password"`
	UserID       string          `json:"userid"`
	Nickname     string          `json:"nickname"`
	Session      string          `json:"session"`
	GroupName    string          `json:"group_name"`
	ProxyURL     string          `json:"proxy_url"`
	ExpireAt     int64           `json:"expireAt"`
	ExpireAtSnak int64           `json:"expire_at"`
	RegisteredAt string          `json:"registeredAt"`
	Identity     *loomy.Identity `json:"identity"`
}

type BatchImportResult struct {
	Added   int      `json:"added"`
	Updated int      `json:"updated"`
	Skipped int      `json:"skipped"`
	Errors  []string `json:"errors"`
}

func (m *Manager) BatchImportJSON(ctx context.Context, rawItems []json.RawMessage, defaultGroup string, overwrite bool, checkQuota bool) *BatchImportResult {
	res := &BatchImportResult{Errors: []string{}}
	var parsed []ImportedAccountJSON
	if strings.TrimSpace(defaultGroup) == "" {
		defaultGroup = "default"
	}

	for i, raw := range rawItems {
		trimmed := strings.TrimSpace(string(raw))
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "[") {
			var arr []ImportedAccountJSON
			if err := json.Unmarshal([]byte(trimmed), &arr); err != nil {
				res.Errors = append(res.Errors, fmt.Sprintf("第 %d 项数组解析失败: %v", i+1, err))
				continue
			}
			parsed = append(parsed, arr...)
			continue
		}
		var wrapper struct {
			Accounts []ImportedAccountJSON `json:"accounts"`
		}
		if err := json.Unmarshal([]byte(trimmed), &wrapper); err == nil && len(wrapper.Accounts) > 0 {
			parsed = append(parsed, wrapper.Accounts...)
			continue
		}
		var single ImportedAccountJSON
		if err := json.Unmarshal([]byte(trimmed), &single); err != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("第 %d 项 JSON 解析失败: %v", i+1, err))
			continue
		}
		parsed = append(parsed, single)
	}

	var toRefresh []int64
	now := time.Now().Unix()
	for idx, item := range parsed {
		phone := strings.TrimSpace(item.Phone)
		if phone == "" {
			phone = strings.TrimSpace(item.LoginID)
		}
		session := strings.TrimSpace(item.Session)
		password := strings.TrimSpace(item.Password)
		userid := strings.TrimSpace(item.UserID)
		nickname := strings.TrimSpace(item.Nickname)
		grp := strings.TrimSpace(item.GroupName)
		if grp == "" {
			grp = defaultGroup
		}

		if session == "" && (phone == "" || password == "") {
			res.Errors = append(res.Errors, fmt.Sprintf("第 %d 条缺少 session 或 账号密码", idx+1))
			res.Skipped++
			continue
		}

		name := strings.TrimSpace(item.Name)
		if name == "" {
			if phone != "" {
				name = "loomy-" + phone
			} else if userid != "" {
				name = "loomy-" + userid
			} else {
				name = fmt.Sprintf("loomy-%d-%d", now, idx+1)
			}
		}

		expireAt := item.ExpireAt
		if expireAt == 0 {
			expireAt = item.ExpireAtSnak
		}
		obtainedAt := now
		if item.RegisteredAt != "" {
			if t, err := time.Parse(time.RFC3339Nano, item.RegisteredAt); err == nil {
				obtainedAt = t.Unix()
				if expireAt == 0 {
					expireAt = obtainedAt + loomy.SessionExpireSeconds
				}
			}
		}
		if session != "" && expireAt == 0 {
			expireAt = now + loomy.SessionExpireSeconds
		}

		ident := loomy.NewIdentity(m.Settings().IdentityMode)
		if item.Identity != nil && !item.Identity.IsEmpty() {
			ident = *item.Identity
		}

		m.mu.Lock()
		var existing *db.Account
		for _, a := range m.accounts {
			if a.Name == name || (userid != "" && a.UserID == userid) || (phone != "" && a.Phone == phone) {
				existing = a
				break
			}
		}
		if existing != nil {
			if !overwrite {
				m.mu.Unlock()
				res.Skipped++
				continue
			}
			if phone != "" {
				existing.Phone = phone
			}
			if userid != "" {
				existing.UserID = userid
			}
			if nickname != "" {
				existing.Nickname = nickname
			}
			if password != "" {
				existing.Password = password
			}
			if grp != "" {
				existing.GroupName = grp
			}
			if item.ProxyURL != "" {
				existing.ProxyURL = strings.TrimSpace(item.ProxyURL)
			}
			if session != "" {
				existing.Session = session
				existing.ObtainedAt = obtainedAt
				existing.ExpireAt = expireAt
				existing.CooldownUntil = 0
				existing.ConsecutiveFailures = 0
				existing.CircuitBroken = false
				existing.LastError = ""
			}
			if item.Identity != nil && !item.Identity.IsEmpty() {
				existing.Identity = ident
			}
			if err := m.store.SaveAccount(existing); err != nil {
				res.Errors = append(res.Errors, fmt.Sprintf("%s 更新失败: %v", name, err))
			} else {
				res.Updated++
				toRefresh = append(toRefresh, existing.ID)
			}
			m.mu.Unlock()
			continue
		}

		acc := &db.Account{
			Name:       name,
			Phone:      phone,
			UserID:     userid,
			Nickname:   nickname,
			Password:   password,
			Session:    session,
			Enabled:    true,
			GroupName:  grp,
			ProxyURL:   strings.TrimSpace(item.ProxyURL),
			ObtainedAt: obtainedAt,
			ExpireAt:   expireAt,
			Identity:   ident,
		}
		if err := m.store.CreateAccount(acc); err != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("%s 入库失败: %v", name, err))
		} else {
			m.accounts = append(m.accounts, acc)
			res.Added++
			toRefresh = append(toRefresh, acc.ID)
		}
		m.mu.Unlock()
	}

	if checkQuota && len(toRefresh) > 0 {
		var wg sync.WaitGroup
		sem := make(chan struct{}, 6)
		for _, id := range toRefresh {
			wg.Add(1)
			go func(aid int64) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				_, _ = m.RefreshQuota(ctx, aid)
			}(id)
		}
		wg.Wait()
	}
	return res
}
