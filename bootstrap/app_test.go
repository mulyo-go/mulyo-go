package bootstrap_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mulyo-go/framework/config"
	mulyotest "github.com/mulyo-go/framework/testing"
	"mulyo-go/bootstrap"
	"mulyo-go/config/registry"
)

func extractCookie(res *httptest.ResponseRecorder, name string) *http.Cookie {
	for _, c := range res.Result().Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func doForm(router http.Handler, method, path string, form url.Values, cookies []*http.Cookie, ajax bool) *httptest.ResponseRecorder {
	var body *strings.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	} else {
		body = strings.NewReader("")
	}
	req := httptest.NewRequest(method, path, body)
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if ajax {
		req.Header.Set("X-Requested-With", "XMLHttpRequest")
		req.Header.Set("Accept", "application/json")
	}
	for _, c := range cookies {
		if c != nil {
			req.AddCookie(c)
		}
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestAppEndToEndSampleSQLiteAuthAndCRUD(t *testing.T) {
	if err := os.Chdir(".."); err != nil {
		t.Fatalf("failed to chdir to project root: %v", err)
	}

	// Isolate SQLite database per test run and release file handle before TempDir cleanup on Windows
	tmpDB := filepath.Join(t.TempDir(), "test_sample.sqlite")
	t.Setenv("DB_SQLITE_PATH", tmpDB)
	t.Cleanup(func() {
		if db := config.DefaultDB(); db != nil {
			if sqlDB, err := db.DB(); err == nil {
				_ = sqlDB.Close()
			}
		}
	})

	registry.RegisterControllers()
	router := bootstrap.NewApp()
	client := mulyotest.New(t, router)

	// 1. Public & health routes
	client.Get("/").
		AssertOK().
		AssertSee("Let's get started").
		AssertSee("Open Sample CRUD")

	client.Get("/home/welcome").
		AssertOK().
		AssertSee("Let's get started")

	client.Get("/api/health").
		AssertOK().
		AssertJSON("status", "ok")

	client.Get("/health/live").
		AssertOK().
		AssertJSON("status", "ok")

	client.Get("/health/ready").
		AssertOK().
		AssertJSON("status", "ready")

	client.Get("/does-not-exist").
		AssertStatus(http.StatusNotFound).
		AssertSee("404")

	// 2. Protected Sample CRUD redirects guest to /auth/login
	recGuest := doForm(router, http.MethodGet, "/sample/product", nil, nil, false)
	if recGuest.Code != http.StatusFound || recGuest.Header().Get("Location") != "/auth/login" {
		t.Fatalf("expected guest redirect 302 -> /auth/login, got %d (%s)", recGuest.Code, recGuest.Header().Get("Location"))
	}

	// 3. Load Login page & capture CSRF token cookie (verify @guest rendered cleanly without raw directives)
	recLoginPage := doForm(router, http.MethodGet, "/auth/login", nil, nil, false)
	if recLoginPage.Code != http.StatusOK {
		t.Fatalf("expected 200 on GET /auth/login, got %d", recLoginPage.Code)
	}
	loginBody := recLoginPage.Body.String()
	for _, raw := range []string{"@auth", "@endauth", "@guest", "@endguest", "@stack", "@push"} {
		if strings.Contains(loginBody, raw) {
			t.Fatalf("found unprocessed directive %q in /auth/login HTML", raw)
		}
	}
	if strings.Contains(loginBody, `href="/auth/logout"`) {
		t.Fatalf("guest /auth/login page should not render Logout link")
	}
	csrfCookie := extractCookie(recLoginPage, "csrf_token")
	if csrfCookie == nil || csrfCookie.Value == "" {
		t.Fatalf("expected csrf_token cookie on GET /auth/login")
	}

	// 4. Login with seeded SQLite admin credentials
	loginForm := url.Values{
		"_token":   {csrfCookie.Value},
		"email":    {"admin@mulyo-go.local"},
		"password": {"password"},
	}
	recLogin := doForm(router, http.MethodPost, "/auth/login", loginForm, []*http.Cookie{csrfCookie}, false)
	if recLogin.Code != http.StatusFound || recLogin.Header().Get("Location") != "/sample/product" {
		t.Fatalf("expected login redirect 302 -> /sample/product, got %d (%s)", recLogin.Code, recLogin.Header().Get("Location"))
	}
	sessCookie := extractCookie(recLogin, "mulyo_session")
	if sessCookie == nil || sessCookie.Value == "" {
		t.Fatalf("expected mulyo_session cookie after login")
	}
	authCookies := []*http.Cookie{csrfCookie, sessCookie}

	// 5. Access protected Products Index page (verify @auth, @stack, Advanced Filter & DataTables JS)
	recIndex := doForm(router, http.MethodGet, "/sample/product", nil, authCookies, false)
	if recIndex.Code != http.StatusOK {
		t.Fatalf("expected 200 on authenticated GET /sample/product, got %d", recIndex.Code)
	}
	indexBody := recIndex.Body.String()
	for _, raw := range []string{"@auth", "@endauth", "@guest", "@endguest", "@stack", "@push"} {
		if strings.Contains(indexBody, raw) {
			t.Fatalf("found unprocessed directive %q in /sample/product HTML", raw)
		}
	}
	if !strings.Contains(indexBody, "Products CRUD") || !strings.Contains(indexBody, "Administrator") || !strings.Contains(indexBody, `href="/auth/logout"`) {
		t.Fatalf("expected Products CRUD view with authenticated navbar")
	}
	if strings.Contains(indexBody, `href="/auth/register"`) {
		t.Fatalf("authenticated /sample/product navbar should not show Register link")
	}
	if !strings.Contains(indexBody, `id="filterDataTable"`) || !strings.Contains(indexBody, `dataTables.min.js`) || !strings.Contains(indexBody, `serverSide: true`) {
		t.Fatalf("expected Advanced Filter form and jQuery DataTables server-side script")
	}

	// 6. Server-side DataTable search & Advanced Filter operator (BETWEEN + LIKE)
	dtForm := url.Values{
		"_token":           {csrfCookie.Value},
		"draw":             {"1"},
		"start":            {"0"},
		"length":           {"10"},
		"search[value]":    {"Keyboard"},
		"columns[0][data]": {"sku"},
		"columns[0][name]": {"products.sku"},
		"columns[1][data]": {"name"},
		"columns[1][name]": {"products.name"},
		"order[0][column]": {"0"},
		"order[0][dir]":    {"asc"},
	}
	recDT := doForm(router, http.MethodPost, "/sample/product/data-table", dtForm, authCookies, true)
	if recDT.Code != http.StatusOK {
		t.Fatalf("expected 200 on POST /sample/product/data-table, got %d: %s", recDT.Code, recDT.Body.String())
	}
	var dtResp struct {
		RecordsTotal    int64            `json:"recordsTotal"`
		RecordsFiltered int64            `json:"recordsFiltered"`
		Data            []map[string]any `json:"data"`
	}
	if err := json.Unmarshal(recDT.Body.Bytes(), &dtResp); err != nil {
		t.Fatalf("failed to parse DataTable JSON: %v", err)
	}
	if dtResp.RecordsTotal != 12 || dtResp.RecordsFiltered != 1 || len(dtResp.Data) != 1 {
		t.Fatalf("unexpected DataTable counts: total=%d filtered=%d rows=%d", dtResp.RecordsTotal, dtResp.RecordsFiltered, len(dtResp.Data))
	}
	if dtResp.Data[0]["sku"] != "MG-001" {
		t.Fatalf("expected SKU MG-001, got %v", dtResp.Data[0]["sku"])
	}

	// 6b. Verify Advanced Filter operator (tempOperator[products.price]=BETWEEN)
	dtFilterForm := url.Values{
		"_token":                       {csrfCookie.Value},
		"draw":                         {"2"},
		"start":                        {"0"},
		"length":                       {"10"},
		"tempOperator[products.price]": {"BETWEEN"},
		"tempSearch[products.price]":   {"1000000 to 2000000"},
	}
	recDTFilter := doForm(router, http.MethodPost, "/sample/product/data-table", dtFilterForm, authCookies, true)
	if recDTFilter.Code != http.StatusOK {
		t.Fatalf("expected 200 on filtered DataTable, got %d: %s", recDTFilter.Code, recDTFilter.Body.String())
	}
	var dtFilterResp struct {
		RecordsTotal    int64            `json:"recordsTotal"`
		RecordsFiltered int64            `json:"recordsFiltered"`
		Data            []map[string]any `json:"data"`
	}
	if err := json.Unmarshal(recDTFilter.Body.Bytes(), &dtFilterResp); err != nil {
		t.Fatalf("failed to parse filtered DataTable JSON: %v", err)
	}
	if dtFilterResp.RecordsFiltered == 0 || dtFilterResp.RecordsFiltered >= dtFilterResp.RecordsTotal {
		t.Fatalf("expected BETWEEN filter to narrow results, got filtered=%d total=%d", dtFilterResp.RecordsFiltered, dtFilterResp.RecordsTotal)
	}

	// 7. Verify method:"POST" constraint rejects GET /sample/product/store with 405
	recMethod := doForm(router, http.MethodGet, "/sample/product/store", nil, authCookies, true)
	if recMethod.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 on GET /sample/product/store, got %d", recMethod.Code)
	}

	// 8. Create product (POST /sample/product/store)
	storeForm := url.Values{
		"_token":   {csrfCookie.Value},
		"sku":      {"MG-999"},
		"name":     {"Mulyo Test Mousepad"},
		"category": {"Workspace"},
		"price":    {"199000"},
		"stock":    {"42"},
		"status":   {"active"},
	}
	recStore := doForm(router, http.MethodPost, "/sample/product/store", storeForm, authCookies, true)
	if recStore.Code != http.StatusCreated {
		t.Fatalf("expected 201 on POST /sample/product/store, got %d: %s", recStore.Code, recStore.Body.String())
	}
	var storeResp struct {
		Data struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(recStore.Body.Bytes(), &storeResp); err != nil || storeResp.Data.ID <= 0 {
		t.Fatalf("expected valid created product id, got %s", recStore.Body.String())
	}
	createdID := fmt.Sprintf("%d", storeResp.Data.ID)

	// 9. Update product (POST /sample/product/update)
	updateForm := url.Values{
		"_token":   {csrfCookie.Value},
		"id":       {createdID},
		"sku":      {"MG-999"},
		"name":     {"Mulyo Test Mousepad XL"},
		"category": {"Workspace"},
		"price":    {"249000"},
		"stock":    {"30"},
		"status":   {"inactive"},
	}
	recUpdate := doForm(router, http.MethodPost, "/sample/product/update", updateForm, authCookies, true)
	if recUpdate.Code != http.StatusOK {
		t.Fatalf("expected 200 on POST /sample/product/update, got %d: %s", recUpdate.Code, recUpdate.Body.String())
	}

	// 10. Delete product (POST /sample/product/delete)
	delForm := url.Values{
		"_token": {csrfCookie.Value},
		"id":     {createdID},
	}
	recDel := doForm(router, http.MethodPost, "/sample/product/delete", delForm, authCookies, true)
	if recDel.Code != http.StatusOK {
		t.Fatalf("expected 200 on POST /sample/product/delete, got %d: %s", recDel.Code, recDel.Body.String())
	}

	// 11. Logout destroys session
	recLogout := doForm(router, http.MethodGet, "/auth/logout", nil, authCookies, false)
	if recLogout.Code != http.StatusFound || recLogout.Header().Get("Location") != "/auth/login" {
		t.Fatalf("expected logout redirect 302 -> /auth/login, got %d", recLogout.Code)
	}
	recAfterLogout := doForm(router, http.MethodGet, "/sample/product", nil, authCookies, false)
	if recAfterLogout.Code != http.StatusFound || recAfterLogout.Header().Get("Location") != "/auth/login" {
		t.Fatalf("expected 302 -> /auth/login after logout, got %d", recAfterLogout.Code)
	}

	// 12. Register a new account and sign in with it
	regForm := url.Values{
		"_token":   {csrfCookie.Value},
		"name":     {"Budi Developer"},
		"email":    {"budi@mulyo-go.local"},
		"password": {"secret123"},
	}
	recReg := doForm(router, http.MethodPost, "/auth/register", regForm, []*http.Cookie{csrfCookie}, false)
	if recReg.Code != http.StatusFound || recReg.Header().Get("Location") != "/auth/login" {
		t.Fatalf("expected register redirect 302 -> /auth/login, got %d", recReg.Code)
	}

	loginNew := url.Values{
		"_token":   {csrfCookie.Value},
		"email":    {"budi@mulyo-go.local"},
		"password": {"secret123"},
	}
	recNewLogin := doForm(router, http.MethodPost, "/auth/login", loginNew, []*http.Cookie{csrfCookie}, false)
	if recNewLogin.Code != http.StatusFound || recNewLogin.Header().Get("Location") != "/sample/product" {
		t.Fatalf("expected new user login redirect 302 -> /sample/product, got %d", recNewLogin.Code)
	}
}
