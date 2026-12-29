package tests

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"image"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/kyxie/mynu"
	"github.com/kyxie/mynu/auth"
)

const adminEmail = "admin@example.test"
const guestEmail = "guest@example.test"
const extraEmail = "extra@example.test"

type sentMail struct {
	recipient string
	auth.Email
}

func testStore(t *testing.T, dataDir, photoDir string) (*mynu.Store, mynu.Config, <-chan sentMail) {
	t.Helper()
	deliver := make(chan sentMail, 20)
	c := mynu.Config{
		AdminEmail: adminEmail,
		Origin:     "https://menu.example.test",
		Secure:     true,
		SendMail: func(to string, message auth.Email) error {
			deliver <- sentMail{to, message}
			return nil
		},
	}
	s, err := mynu.Open(dataDir, photoDir, c)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s, c, deliver
}

func send(t *testing.T, handler http.Handler, req *http.Request, cookie *http.Cookie, status int) *httptest.ResponseRecorder {
	t.Helper()
	if cookie != nil {
		req.AddCookie(cookie)
	}
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != status {
		t.Fatalf("%s %s returned %d, want %d (%s)", req.Method, req.URL.Path, res.Code, status, res.Body.String())
	}
	if res.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("API response can be cached")
	}
	return res
}

func call(t *testing.T, handler http.Handler, method, path string, body map[string]string, cookie *http.Cookie, status int) *httptest.ResponseRecorder {
	t.Helper()
	raw, _ := json.Marshal(body)
	return send(t, handler, httptest.NewRequest(method, path, bytes.NewReader(raw)), cookie, status)
}

func decode[T any](t *testing.T, res *httptest.ResponseRecorder) T {
	t.Helper()
	var data T
	if err := json.Unmarshal(res.Body.Bytes(), &data); err != nil {
		t.Fatal(err)
	}
	return data
}

func mailedToken(t *testing.T, deliver <-chan sentMail, email string) string {
	t.Helper()
	select {
	case message := <-deliver:
		if message.recipient != email {
			t.Fatal("email sent to the wrong recipient")
		}
		token := regexp.MustCompile(`https://menu\.example\.test/#access/([0-9a-f]{64})`).FindStringSubmatch(message.Text)
		if token == nil || !strings.Contains(message.HTML, `href="`+token[0]+`"`) || !strings.Contains(message.HTML, "Create account") {
			t.Fatal("missing email link")
		}
		return token[1]
	case <-time.After(time.Second):
		t.Fatal("missing email")
	}
	return ""
}

func register(t *testing.T, h http.Handler, token, name string) {
	t.Helper()
	res := call(t, h, "POST", "/api/access/accept", map[string]string{"token": token, "name": name}, nil, 200)
	if len(res.Result().Cookies()) != 0 {
		t.Fatal("registration link established a login session")
	}
}

func mailedCode(t *testing.T, deliver <-chan sentMail, email string) string {
	t.Helper()
	select {
	case message := <-deliver:
		code := regexp.MustCompile(`(?m)^[0-9]{6}$`).FindString(message.Text)
		if message.recipient != email || code == "" || !regexp.MustCompile(`>\s*`+code+`\s*<`).MatchString(message.HTML) ||
			strings.Contains(message.Text, "https://") || strings.Contains(message.HTML, "href=") {
			t.Fatal("expected a login code in both email formats without a link")
		}
		return code
	case <-time.After(time.Second):
		t.Fatal("missing login code email")
		return ""
	}
}

func sessionCookie(t *testing.T, res *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	cookies := res.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].Secure || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteLaxMode {
		t.Fatal("missing or unsafe session cookie")
	}
	return cookies[0]
}

func login(t *testing.T, h http.Handler, deliver <-chan sentMail, email string) *http.Cookie {
	t.Helper()
	call(t, h, "POST", "/api/sign-in", map[string]string{"email": email}, nil, 202)
	code := mailedCode(t, deliver, email)
	return sessionCookie(t, call(t, h, "POST", "/api/sign-in/verify", map[string]string{"email": email, "code": code}, nil, 200))
}

func expectMenuEmail(t *testing.T, deliver <-chan sentMail, email string) {
	t.Helper()
	select {
	case message := <-deliver:
		if message.recipient != email || strings.Contains(message.Text, "#access/") || strings.Contains(message.HTML, "href=") ||
			!strings.Contains(message.HTML, "Join a shared menu") {
			t.Fatal("menu invitation email contains unexpected actions")
		}
	default:
		t.Fatal("missing menu invitation email")
	}
}

func TestLoginCodes(t *testing.T) {
	dataDir := t.TempDir()
	s, _, deliver := testStore(t, dataDir, t.TempDir())
	h := s.Handler()
	requestCode := func(email string) {
		call(t, h, "POST", "/api/sign-in", map[string]string{"email": email}, nil, 202)
	}
	resendCode := func(email string) {
		call(t, h, "POST", "/api/sign-in/resend", map[string]string{"email": email}, nil, 202)
	}
	verify := func(email, code string, status int) *httptest.ResponseRecorder {
		return call(t, h, "POST", "/api/sign-in/verify", map[string]string{"email": email, "code": code}, nil, status)
	}
	expectNoMail := func() {
		t.Helper()
		select {
		case <-deliver:
			t.Fatal("unexpected login email")
		case <-time.After(50 * time.Millisecond):
		}
	}
	wrongCode := func(code string) string {
		if code == "000000" {
			return "000001"
		}
		return "000000"
	}

	requestCode(guestEmail)
	resendCode(guestEmail)
	expectNoMail()
	admin := login(t, h, deliver, adminEmail)
	call(t, h, "POST", "/api/invitations", map[string]string{"email": guestEmail}, admin, 204)
	token := mailedToken(t, deliver, guestEmail)
	requestCode(guestEmail)
	expectNoMail()
	register(t, h, token, "Guest")

	db, err := sql.Open("sqlite", filepath.Join(dataDir, "mynu.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	updateCodeTime := func(query string, age time.Duration) {
		t.Helper()
		if _, err := db.Exec(query, time.Now().Add(-age).Unix(), guestEmail); err != nil {
			t.Fatal(err)
		}
	}
	endCooldown := func() {
		updateCodeTime("UPDATE login_codes SET created = ? WHERE email = ?", 2*time.Minute)
	}
	expireCode := func() {
		updateCodeTime("UPDATE login_codes SET expires = ? WHERE email = ?", time.Minute)
	}

	requestCode(" GUEST@example.test ")
	code := mailedCode(t, deliver, guestEmail)
	endCooldown()
	requestCode(guestEmail)
	expectNoMail()
	verify(adminEmail, code, 400)
	verify(guestEmail, wrongCode(code), 400)
	res := verify(guestEmail, code, 200)
	account := decode[struct{ User user }](t, res).User
	if account.Email != guestEmail {
		t.Fatal("login returned a different user")
	}
	if active := decode[user](t, call(t, h, "GET", "/api/account", nil, sessionCookie(t, res), 200)); active != account {
		t.Fatal("login session belongs to a different user")
	}
	verify(guestEmail, code, 400)

	requestCode(guestEmail)
	oldCode := mailedCode(t, deliver, guestEmail)
	resendCode(guestEmail)
	expectNoMail()
	endCooldown()
	resendCode(guestEmail)
	code = mailedCode(t, deliver, guestEmail)
	verify(guestEmail, oldCode, 400)
	res = verify(guestEmail, code, 200)
	remaining := decode[struct{ ResendAfterSeconds int }](t, res).ResendAfterSeconds
	if remaining < 1 || remaining > 60 {
		t.Fatal("recent login did not report its remaining resend cooldown")
	}
	call(t, h, "POST", "/api/sign-out", nil, sessionCookie(t, res), 204)
	requestCode(guestEmail)
	expectNoMail()
	verify(guestEmail, code, 400)

	endCooldown()
	requestCode(guestEmail)
	code = mailedCode(t, deliver, guestEmail)
	for range 5 {
		verify(guestEmail, wrongCode(code), 400)
	}
	verify(guestEmail, code, 400)
	endCooldown()
	requestCode(guestEmail)
	code = mailedCode(t, deliver, guestEmail)
	expireCode()
	verify(guestEmail, code, 400)
}

func defaultMenu(t *testing.T, h http.Handler, session *http.Cookie) string {
	t.Helper()
	menus := decode[[]menuInfo](t, call(t, h, "GET", "/api/menus", nil, session, 200))
	if len(menus) != 1 || !menus[0].Owner {
		t.Fatal("missing default menu")
	}
	return menus[0].ID
}

func TestInvitationsAndMenuPrivacy(t *testing.T) {
	s, _, deliver := testStore(t, t.TempDir(), t.TempDir())
	h := s.Handler()
	admin := login(t, h, deliver, adminEmail)
	if !decode[user](t, call(t, h, "GET", "/api/account", nil, admin, 200)).Admin {
		t.Fatal("configured administrator is not an admin")
	}
	shared := defaultMenu(t, h, admin)
	sharedPath := "/api/menus/" + shared
	private := decode[menuInfo](t, call(t, h, "POST", "/api/menus", map[string]string{"name": "Private"}, admin, 200))
	privatePath := "/api/menus/" + private.ID

	var jpegBytes bytes.Buffer
	if err := jpeg.Encode(&jpegBytes, image.NewRGBA(image.Rect(0, 0, 12, 12)), nil); err != nil {
		t.Fatal(err)
	}
	publicDish := decode[menu](t, send(t, h, form(t, "POST", sharedPath+"/dishes", "Soup", jpegBytes.Bytes(),
		meal{Date: "2026-12-29", Slot: "dinner"}), admin, 200)).Dishes[0]
	privateDish := decode[menu](t, send(t, h, form(t, "POST", privatePath+"/dishes", "Private dish", jpegBytes.Bytes()), admin, 200)).Dishes[0]
	call(t, h, "GET", "/api/photos/"+publicDish.ID, nil, nil, 401)
	call(t, h, "GET", sharedPath, nil, nil, 401)

	call(t, h, "POST", sharedPath+"/invitations", map[string]string{"email": guestEmail}, admin, 204)
	token := mailedToken(t, deliver, guestEmail)
	body := map[string]string{"token": token}
	call(t, h, "POST", "/api/access/preview", body, admin, 409)
	link := decode[accessLink](t, call(t, h, "POST", "/api/access/preview", body, nil, 200))
	if !link.NewUser || link.Email != guestEmail {
		t.Fatal("unexpected invitation preview")
	}
	call(t, h, "POST", "/api/access/accept", body, nil, 400)
	register(t, h, token, "Guest")
	call(t, h, "POST", "/api/access/accept", body, nil, 404)
	guest := login(t, h, deliver, guestEmail)
	guestAccount := decode[user](t, call(t, h, "GET", "/api/account", nil, guest, 200))
	if guestAccount.Admin || guestAccount.Email != guestEmail {
		t.Fatal("invitation granted unexpected account privileges")
	}
	menus := decode[[]menuInfo](t, call(t, h, "GET", "/api/menus", nil, guest, 200))
	if len(menus) != 2 || !menus[0].Owner || menus[1].ID != shared || menus[1].Owner {
		t.Fatal("menu list does not reflect ownership and membership")
	}
	guestPath := "/api/menus/" + menus[0].ID
	data := decode[menu](t, call(t, h, "GET", sharedPath, nil, guest, 200))
	if len(data.Dishes) != 1 || data.Dishes[0] != publicDish || len(data.Meals) != 0 {
		t.Fatal("shared menu returned incorrect dishes or exposed private meals")
	}
	members := decode[[]user](t, call(t, h, "GET", sharedPath+"/members", nil, guest, 200))
	if len(members) != 2 || members[1].ID != guestAccount.ID {
		t.Fatal("member cannot see the shared menu membership")
	}
	call(t, h, "GET", "/api/photos/"+publicDish.ID, nil, guest, 200)
	call(t, h, "GET", "/api/photos/"+privateDish.ID, nil, guest, 404)
	call(t, h, "GET", privatePath, nil, guest, 404)
	call(t, h, "GET", guestPath, nil, admin, 404)
	call(t, h, "GET", privatePath+"/members", nil, guest, 404)
	send(t, h, form(t, "PATCH", sharedPath+"/dishes/"+publicDish.ID, "Other", nil), guest, 404)
	send(t, h, form(t, "PATCH", guestPath+"/dishes/"+publicDish.ID, "Other", nil), guest, 404)
	call(t, h, "POST", sharedPath+"/invitations", map[string]string{"email": extraEmail}, guest, 404)
	call(t, h, "POST", "/api/invitations", map[string]string{"email": extraEmail}, guest, 403)
	call(t, h, "POST", guestPath+"/invitations", map[string]string{"email": extraEmail}, guest, 403)
	call(t, h, "POST", "/api/invitations/"+shared+"/accept", nil, guest, 404)

	call(t, h, "POST", "/api/invitations", map[string]string{"email": extraEmail}, admin, 204)
	siteInvite := mailedToken(t, deliver, extraEmail)
	call(t, h, "POST", guestPath+"/invitations", map[string]string{"email": extraEmail}, guest, 204)
	expectMenuEmail(t, deliver, extraEmail)
	call(t, h, "POST", privatePath+"/invitations", map[string]string{"email": extraEmail}, admin, 204)
	extraMenuToken := mailedToken(t, deliver, extraEmail)
	register(t, h, siteInvite, "Extra")
	extraMenuLink := map[string]string{"token": extraMenuToken}
	call(t, h, "POST", "/api/access/accept", extraMenuLink, nil, 401)
	extra := login(t, h, deliver, extraEmail)
	pending := decode[[]pendingMenu](t, call(t, h, "GET", "/api/invitations", nil, extra, 200))
	if len(pending) != 2 || pending[0].ID != menus[0].ID || pending[1].ID != private.ID {
		t.Fatal("pending invitations are incorrect")
	}
	call(t, h, "POST", "/api/invitations/"+menus[0].ID+"/accept", nil, extra, 204)
	call(t, h, "GET", guestPath, nil, extra, 200)
	call(t, h, "POST", "/api/access/accept", extraMenuLink, extra, 200)
	call(t, h, "POST", "/api/access/preview", extraMenuLink, extra, 404)
	call(t, h, "POST", privatePath+"/invitations", map[string]string{"email": guestEmail}, admin, 204)
	expectMenuEmail(t, deliver, guestEmail)
	call(t, h, "POST", "/api/invitations/"+private.ID+"/accept", nil, guest, 204)

	call(t, h, "DELETE", sharedPath+"/members/"+guestAccount.ID, nil, admin, 204)
	call(t, h, "GET", sharedPath, nil, guest, 404)
	call(t, h, "GET", "/api/photos/"+publicDish.ID, nil, guest, 404)
	call(t, h, "POST", "/api/sign-out", nil, admin, 204)
	call(t, h, "GET", "/api/account", nil, admin, 401)
}

func TestDeletingLastMenuCreatesPrivateReplacement(t *testing.T) {
	s, _, deliver := testStore(t, t.TempDir(), t.TempDir())
	h := s.Handler()
	admin := login(t, h, deliver, adminEmail)
	id := defaultMenu(t, h, admin)
	path := "/api/menus/" + id
	req := httptest.NewRequest("DELETE", path, nil)
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	send(t, h, req, admin, 403)
	replacement := decode[menuInfo](t, call(t, h, "DELETE", path, nil, admin, 200))
	if replacement.ID == id || replacement.ID != defaultMenu(t, h, admin) {
		t.Fatal("incorrect replacement menu")
	}
	call(t, h, "GET", path, nil, admin, 404)
}

func TestAccountProfileAndDeletion(t *testing.T) {
	photoDir := t.TempDir()
	s, _, deliver := testStore(t, t.TempDir(), photoDir)
	h := s.Handler()
	admin := login(t, h, deliver, adminEmail)
	adminMenu := "/api/menus/" + defaultMenu(t, h, admin)
	call(t, h, "POST", adminMenu+"/invitations", map[string]string{"email": guestEmail}, admin, 204)
	register(t, h, mailedToken(t, deliver, guestEmail), "Guest")
	guest := login(t, h, deliver, guestEmail)
	guestMenus := decode[[]menuInfo](t, call(t, h, "GET", "/api/menus", nil, guest, 200))
	guestMenu := "/api/menus/" + guestMenus[0].ID
	var jpegBytes bytes.Buffer
	if err := jpeg.Encode(&jpegBytes, image.NewRGBA(image.Rect(0, 0, 12, 12)), nil); err != nil {
		t.Fatal(err)
	}
	photo := jpegBytes.Bytes()
	dish := decode[menu](t, send(t, h, form(t, "POST", guestMenu+"/dishes", "Soup", photo), guest, 200)).Dishes[0]
	call(t, h, "GET", "/api/photos/"+dish.ID, nil, guest, 200)
	first := decode[user](t, send(t, h, form(t, "PATCH", "/api/account", "Guest", photo), guest, 200))
	updated := decode[user](t, send(t, h, form(t, "PATCH", "/api/account", " New name ", photo), guest, 200))
	if updated.Name != "New name" || updated.Avatar == "" || updated.Avatar == first.Avatar {
		t.Fatal("profile update did not replace the avatar and trim the name")
	}
	send(t, h, form(t, "PATCH", "/api/account", "Invalid update", []byte("invalid")), guest, 400)
	if got := decode[user](t, call(t, h, "GET", "/api/account", nil, guest, 200)); got != updated {
		t.Fatal("profile changed after invalid upload")
	}
	updated = decode[user](t, send(t, h, form(t, "PATCH", "/api/account", "Renamed", nil), guest, 200))
	avatarPath := "/api/account/avatar/" + updated.Avatar
	if res := call(t, h, "GET", avatarPath, nil, guest, 200); !bytes.Equal(res.Body.Bytes(), photo) {
		t.Fatal("avatar photo mismatch after name-only update")
	}
	call(t, h, "GET", avatarPath, nil, admin, 404)
	call(t, h, "GET", avatarPath, nil, nil, 401)
	call(t, h, "DELETE", "/api/account", nil, admin, 403)
	res := call(t, h, "DELETE", "/api/account", nil, guest, 204)
	if sessionCookie(t, res).MaxAge >= 0 {
		t.Fatal("account deletion did not clear the session cookie")
	}
	call(t, h, "GET", "/api/account", nil, guest, 401)
	members := decode[[]user](t, call(t, h, "GET", adminMenu+"/members", nil, admin, 200))
	if len(members) != 1 || members[0].ID == updated.ID {
		t.Fatal("deleted account still belongs to the administrator's menu")
	}
	entries, err := os.ReadDir(photoDir)
	if err != nil || len(entries) != 0 {
		t.Fatalf("photo directory still contains data for the deleted account: %v (%v)", entries, err)
	}
}

func TestLegacyMenuMigration(t *testing.T) {
	dataDir, photoDir := t.TempDir(), t.TempDir()
	const id = "11111111111111111111111111111111"
	raw, _ := json.Marshal(menu{
		Dishes: []dish{{id, "Legacy soup"}, {"22222222222222222222222222222222", "Older dish"}},
		Meals:  []meal{{"2026-12-28", "dinner", id}},
	})
	if err := os.WriteFile(filepath.Join(dataDir, "menu.json"), raw, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(photoDir, id+".jpg"), []byte("existing JPEG"), 0600); err != nil {
		t.Fatal(err)
	}
	s, _, deliver := testStore(t, dataDir, photoDir)
	h := s.Handler()
	admin := login(t, h, deliver, adminEmail)
	path := "/api/menus/" + defaultMenu(t, h, admin)
	data := decode[menu](t, call(t, h, "GET", path, nil, admin, 200))
	if len(data.Dishes) != 2 || data.Dishes[0].ID != id || len(data.Meals) != 1 || data.Meals[0].Dish != id {
		t.Fatal("menu migration did not preserve dishes, order and meals")
	}
	photo := call(t, h, "GET", "/api/photos/"+id, nil, admin, 200)
	if photo.Body.String() != "existing JPEG" {
		t.Fatal("menu migration did not preserve photo")
	}
}

func TestResendRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			From, Subject, Text, HTML string
			To                        []string
		}
		err := json.NewDecoder(r.Body).Decode(&payload)
		if r.Method != "POST" || r.URL.Path != "/emails" || r.Header.Get("Authorization") != "Bearer test-key" ||
			err != nil || len(payload.To) != 1 || payload.To[0] != guestEmail ||
			payload.From != "Mynu <sender@example.test>" || payload.Subject != "Invitation" ||
			!strings.Contains(payload.Text, "#access/") || !strings.Contains(payload.HTML, `href="https://menu.example.test/#access/example"`) {
			t.Error("unexpected Resend request")
			w.WriteHeader(400)
			return
		}
		w.WriteHeader(200)
	}))
	defer server.Close()
	mail := auth.ResendMailer(server.URL+"/emails", "test-key", "Mynu <sender@example.test>")
	if err := mail(guestEmail, auth.Email{
		Subject: "Invitation",
		Text:    "https://menu.example.test/#access/example",
		HTML:    `<a href="https://menu.example.test/#access/example">Create account</a>`,
	}); err != nil {
		t.Fatal(err)
	}
}

func TestAuthenticationSurvivesRestart(t *testing.T) {
	dataDir, photoDir := t.TempDir(), t.TempDir()
	s, config, deliver := testStore(t, dataDir, photoDir)
	h := s.Handler()
	admin := login(t, h, deliver, adminEmail)
	call(t, h, "POST", "/api/invitations", map[string]string{"email": guestEmail}, admin, 204)
	guestToken := mailedToken(t, deliver, guestEmail)
	register(t, h, guestToken, "Guest")
	call(t, h, "POST", "/api/sign-in", map[string]string{"email": guestEmail}, nil, 202)
	staleCode := mailedCode(t, deliver, guestEmail)
	call(t, h, "POST", "/api/invitations", map[string]string{"email": extraEmail}, admin, 204)
	pendingToken := mailedToken(t, deliver, extraEmail)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := mynu.Open(dataDir, photoDir, config)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	h = reopened.Handler()
	call(t, h, "GET", "/api/account", nil, admin, 200)
	register(t, h, pendingToken, "Extra")
	call(t, h, "POST", "/api/sign-in/verify", map[string]string{"email": guestEmail, "code": staleCode}, nil, 400)
	guest := login(t, h, deliver, guestEmail)
	call(t, h, "GET", "/api/account", nil, guest, 200)
}
