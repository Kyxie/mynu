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
		if token == nil || !strings.Contains(message.HTML, `href="`+token[0]+`"`) {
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

func TestAccountPreferences(t *testing.T) {
	dataDir, photoDir := t.TempDir(), t.TempDir()
	s, config, deliver := testStore(t, dataDir, photoDir)
	h := s.Handler()
	admin := login(t, h, deliver, adminEmail)
	call(t, h, "POST", "/api/invitations", map[string]string{"email": guestEmail}, admin, 204)
	register(t, h, mailedToken(t, deliver, guestEmail), "Guest")
	guest := login(t, h, deliver, guestEmail)

	type preferences struct {
		Locale        string
		Theme         string
		WeekStart     int
		Notifications bool
	}
	read := func(h http.Handler, cookie *http.Cookie, want preferences) {
		t.Helper()
		account := decode[struct{ Preferences preferences }](t, call(t, h, "GET", "/api/account", nil, cookie, 200))
		if account.Preferences != want {
			t.Fatalf("preferences = %+v, want %+v", account.Preferences, want)
		}
	}
	patch := func(cookie *http.Cookie, body string, status int) {
		t.Helper()
		const path = "/api/account/preferences"
		send(t, h, httptest.NewRequest("PATCH", path, strings.NewReader(body)), cookie, status)
	}
	defaults := preferences{"zh-CN", "brown", 0, false}
	read(h, guest, defaults)
	patch(nil, `{"theme":"white"}`, 401)
	patch(guest, `{"theme":"white","weekStart":2}`, 400)
	read(h, guest, defaults)
	patch(guest, `{"initialize":true,"locale":"en","theme":"white"}`, 200)
	patch(guest, `{"weekStart":1,"notifications":true}`, 200)
	fixture, err := sql.Open("sqlite", filepath.Join(dataDir, "mynu.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer fixture.Close()
	if _, err := fixture.Exec("UPDATE login_codes SET created = ? WHERE email = ?", time.Now().Add(-2*time.Minute).Unix(), guestEmail); err != nil {
		t.Fatal(err)
	}
	input := map[string]string{"email": guestEmail}
	call(t, h, "POST", "/api/sign-in/resend", input, nil, 202)
	input["code"] = mailedCode(t, deliver, guestEmail)
	otherBrowser := sessionCookie(t, call(t, h, "POST", "/api/sign-in/verify", input, nil, 200))
	want := preferences{"en", "white", 1, true}
	read(h, otherBrowser, want)
	patch(otherBrowser, `{"initialize":true,"locale":"zh-CN","theme":"black"}`, 200)
	read(h, guest, want)
	read(h, admin, defaults)

	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := mynu.Open(dataDir, photoDir, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { reopened.Close() })
	read(reopened.Handler(), otherBrowser, want)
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

func createTestMenu(t *testing.T, h http.Handler, session *http.Cookie, name string) string {
	t.Helper()
	return decode[menuInfo](t, call(t, h, "POST", "/api/menus", map[string]string{"name": name}, session, 200)).ID
}

func TestInvitationsAndMenuPrivacy(t *testing.T) {
	s, _, deliver := testStore(t, t.TempDir(), t.TempDir())
	h := s.Handler()
	admin := login(t, h, deliver, adminEmail)
	if !decode[user](t, call(t, h, "GET", "/api/account", nil, admin, 200)).Admin {
		t.Fatal("configured administrator is not an admin")
	}
	if menus := decode[[]menuInfo](t, call(t, h, "GET", "/api/menus", nil, admin, 200)); len(menus) != 0 {
		t.Fatal("a fresh administrator already owns a menu")
	}
	shared := createTestMenu(t, h, admin, "Shared")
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
	if len(menus) != 1 || menus[0].ID != shared || menus[0].Owner {
		t.Fatal("a direct registration invitation should grant only the shared menu")
	}
	guestMenu := createTestMenu(t, h, guest, "Guest menu")
	guestPath := "/api/menus/" + guestMenu
	data := decode[menu](t, call(t, h, "GET", sharedPath, nil, guest, 200))
	if len(data.Dishes) != 1 || data.Dishes[0] != publicDish ||
		len(data.Meals) != 1 || data.Meals[0].Dish != publicDish.ID {
		t.Fatal("shared menu did not include its dishes and calendar")
	}
	members := decode[[]user](t, call(t, h, "GET", sharedPath+"/members", nil, guest, 200))
	if len(members) != 2 || members[1].ID != guestAccount.ID {
		t.Fatal("member cannot see the shared menu membership")
	}
	call(t, h, "GET", "/api/photos/"+publicDish.ID, nil, guest, 200)
	mealPath := sharedPath + "/meals/2026-12-29/dinner/" + publicDish.ID
	privateMeal := decode[struct{ Meals []struct{ Photo string } }](t,
		send(t, h, form(t, "PUT", mealPath, "", jpegBytes.Bytes()), admin, 200)).Meals[0]
	call(t, h, "GET", "/api/photos/"+privateMeal.Photo, nil, admin, 200)
	call(t, h, "GET", "/api/photos/"+privateMeal.Photo, nil, guest, 404)
	sharedData := decode[struct{ Meals []struct{ Photo string } }](t, call(t, h, "GET", sharedPath, nil, guest, 200))
	if len(sharedData.Meals) != 1 || sharedData.Meals[0].Photo != "" {
		t.Fatal("shared calendar exposed a private photo")
	}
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
	guestMenuToken := mailedToken(t, deliver, extraEmail)
	call(t, h, "POST", guestPath+"/invitations", map[string]string{"email": extraEmail}, guest, 204)
	mailedToken(t, deliver, extraEmail)
	recipients := decode[[]menuMember](t, call(t, h, "GET", guestPath+"/members", nil, guest, 200))
	if len(recipients) != 2 || !recipients[1].Pending || recipients[1].Name != extraEmail {
		t.Fatal("resending must leave one pending invitation for the email")
	}
	call(t, h, "POST", "/api/access/preview", map[string]string{"token": guestMenuToken}, nil, 200)
	call(t, h, "POST", privatePath+"/invitations", map[string]string{"email": extraEmail}, admin, 204)
	extraMenuToken := mailedToken(t, deliver, extraEmail)
	register(t, h, siteInvite, "Extra")
	extraMenuLink := map[string]string{"token": extraMenuToken}
	call(t, h, "POST", "/api/access/accept", extraMenuLink, nil, 401)
	extra := login(t, h, deliver, extraEmail)
	if menus := decode[[]menuInfo](t, call(t, h, "GET", "/api/menus", nil, extra, 200)); len(menus) != 0 {
		t.Fatal("registration unexpectedly created a default menu")
	}
	pending := decode[[]pendingMenu](t, call(t, h, "GET", "/api/invitations", nil, extra, 200))
	if len(pending) != 2 || pending[0].ID != guestMenu || pending[1].ID != private.ID {
		t.Fatal("pending invitations are incorrect")
	}
	call(t, h, "POST", "/api/invitations/"+guestMenu+"/accept", nil, extra, 204)
	call(t, h, "GET", guestPath, nil, extra, 200)
	recipients = decode[[]menuMember](t, call(t, h, "GET", guestPath+"/members", nil, guest, 200))
	if len(recipients) != 2 || recipients[1].Pending || recipients[1].Name != "Extra" {
		t.Fatal("owner roster did not replace the pending invitation with the member")
	}
	call(t, h, "POST", "/api/access/accept", map[string]string{"token": guestMenuToken}, extra, 404)
	call(t, h, "POST", "/api/access/accept", extraMenuLink, extra, 200)
	call(t, h, "POST", "/api/access/preview", extraMenuLink, extra, 404)
	call(t, h, "POST", privatePath+"/invitations", map[string]string{"email": guestEmail}, admin, 204)
	guestMenuLink := map[string]string{"token": mailedToken(t, deliver, guestEmail)}
	recipients = decode[[]menuMember](t, call(t, h, "GET", privatePath+"/members", nil, admin, 200))
	if len(recipients) != 3 || !recipients[2].Pending || recipients[2].Name != "Guest" {
		t.Fatal("owner cannot see the existing user as pending")
	}
	recipients = decode[[]menuMember](t, call(t, h, "GET", privatePath+"/members", nil, extra, 200))
	if len(recipients) != 2 {
		t.Fatal("a member can see someone else's pending invitation")
	}
	call(t, h, "POST", "/api/access/accept", guestMenuLink, nil, 401)
	call(t, h, "POST", "/api/access/accept", guestMenuLink, extra, 409)
	call(t, h, "POST", "/api/access/accept", guestMenuLink, guest, 200)
	call(t, h, "POST", "/api/invitations/"+private.ID+"/accept", nil, guest, 404)
	if pending := decode[[]pendingMenu](t, call(t, h, "GET", "/api/invitations", nil, guest, 200)); len(pending) != 0 {
		t.Fatal("link acceptance left a pending invitation in the app")
	}

	call(t, h, "DELETE", sharedPath+"/members/"+guestAccount.ID, nil, admin, 204)
	call(t, h, "GET", sharedPath, nil, guest, 404)
	call(t, h, "GET", "/api/photos/"+publicDish.ID, nil, guest, 404)
	call(t, h, "POST", "/api/sign-out", nil, admin, 204)
	call(t, h, "GET", "/api/account", nil, admin, 401)
}

func TestDeletingLastMenuLeavesNoMenu(t *testing.T) {
	s, _, deliver := testStore(t, t.TempDir(), t.TempDir())
	h := s.Handler()
	admin := login(t, h, deliver, adminEmail)
	id := createTestMenu(t, h, admin, "First menu")
	path := "/api/menus/" + id
	req := httptest.NewRequest("DELETE", path, nil)
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	send(t, h, req, admin, 403)
	call(t, h, "DELETE", path, nil, admin, 200)
	if menus := decode[[]menuInfo](t, call(t, h, "GET", "/api/menus", nil, admin, 200)); len(menus) != 0 {
		t.Fatal("deleting the last menu created a replacement")
	}
	call(t, h, "GET", path, nil, admin, 404)
}

func TestAdminUserList(t *testing.T) {
	s, _, deliver := testStore(t, t.TempDir(), t.TempDir())
	h := s.Handler()
	const path = "/api/admin/users"
	call(t, h, "GET", path, nil, nil, 401)
	admin := login(t, h, deliver, adminEmail)
	call(t, h, "POST", "/api/invitations", map[string]string{"email": guestEmail}, admin, 204)
	register(t, h, mailedToken(t, deliver, guestEmail), "Guest")
	call(t, h, "POST", "/api/invitations", map[string]string{"email": extraEmail}, admin, 204)
	mailedToken(t, deliver, extraEmail)
	accounts := decode[[]user](t, call(t, h, "GET", path, nil, admin, 200))
	if len(accounts) != 2 || accounts[0].Email != adminEmail || !accounts[0].Admin ||
		accounts[1].Email != guestEmail || accounts[1].Name != "Guest" || accounts[1].Admin ||
		accounts[1].ID == "" || accounts[1].Avatar != "" {
		t.Fatal("expected the administrator and the registered guest in the user list")
	}
	guest := login(t, h, deliver, guestEmail)
	call(t, h, "GET", path, nil, guest, 403)

	var jpegBytes bytes.Buffer
	if err := jpeg.Encode(&jpegBytes, image.NewRGBA(image.Rect(0, 0, 12, 12)), nil); err != nil {
		t.Fatal(err)
	}
	photo := jpegBytes.Bytes()
	first := decode[user](t, send(t, h, form(t, "PATCH", "/api/account", "Guest", photo), guest, 200))
	updated := decode[user](t, send(t, h, form(t, "PATCH", "/api/account", "Guest", photo), guest, 200))
	accounts = decode[[]user](t, call(t, h, "GET", path, nil, admin, 200))
	if len(accounts) != 2 || accounts[1].Avatar == "" || accounts[1].Avatar != updated.Avatar {
		t.Fatal("user list did not return the updated avatar")
	}
	const avatars = "/api/admin/avatars/"
	avatarPath := avatars + accounts[1].Avatar
	res := call(t, h, "GET", avatarPath, nil, admin, 200)
	if !bytes.Equal(res.Body.Bytes(), photo) || res.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("expected the uploaded avatar with caching disabled")
	}
	call(t, h, "GET", avatarPath, nil, guest, 403)
	call(t, h, "GET", avatarPath, nil, nil, 401)
	call(t, h, "GET", avatars+first.Avatar, nil, admin, 404)
}

func TestBlockingAccountRevokesAccess(t *testing.T) {
	dataDir, photoDir := t.TempDir(), t.TempDir()
	s, config, deliver := testStore(t, dataDir, photoDir)
	h := s.Handler()
	admin := login(t, h, deliver, adminEmail)
	menuPath := "/api/menus/" + createTestMenu(t, h, admin, "Shared menu")
	call(t, h, "POST", menuPath+"/invitations", map[string]string{"email": guestEmail}, admin, 204)
	register(t, h, mailedToken(t, deliver, guestEmail), "Guest")
	guest := login(t, h, deliver, guestEmail)
	account := decode[user](t, call(t, h, "GET", "/api/account", nil, guest, 200))
	adminAccount := decode[user](t, call(t, h, "GET", "/api/account", nil, admin, 200))
	path := "/api/admin/users/" + account.ID + "/block"
	call(t, h, "PUT", path, nil, nil, 401)
	call(t, h, "PUT", path, nil, guest, 403)
	call(t, h, "DELETE", path, nil, guest, 403)
	call(t, h, "PUT", "/api/admin/users/"+adminAccount.ID+"/block", nil, admin, 403)
	call(t, h, "PUT", "/api/admin/users/unknown/block", nil, admin, 404)

	db, err := sql.Open("sqlite", filepath.Join(dataDir, "mynu.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec("UPDATE login_codes SET created = ? WHERE email = ?", time.Now().Add(-2*time.Minute).Unix(), guestEmail); err != nil {
		t.Fatal(err)
	}
	loginInput := map[string]string{"email": guestEmail}
	call(t, h, "POST", "/api/sign-in/resend", loginInput, nil, 202)
	loginInput["code"] = mailedCode(t, deliver, guestEmail)
	call(t, h, "PUT", path, nil, admin, 204)
	call(t, h, "PUT", path, nil, admin, 204)
	call(t, h, "GET", menuPath, nil, guest, 401)
	call(t, h, "POST", "/api/sign-in/verify", loginInput, nil, 400)

	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := mynu.Open(dataDir, photoDir, config)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	h = reopened.Handler()
	type directoryAccount struct {
		user
		Blocked bool
	}
	accounts := decode[[]directoryAccount](t, call(t, h, "GET", "/api/admin/users", nil, admin, 200))
	if len(accounts) != 2 || accounts[0].Blocked || accounts[1].ID != account.ID || !accounts[1].Blocked {
		t.Fatal("expected only the guest account to remain blocked after restart")
	}
	for _, endpoint := range []string{"/api/sign-in", "/api/sign-in/resend"} {
		call(t, h, "POST", endpoint, loginInput, nil, 202)
	}
	select {
	case <-deliver:
		t.Fatal("a blocked account received a login code")
	case <-time.After(100 * time.Millisecond):
	}
	call(t, h, "POST", "/api/sign-in/verify", loginInput, nil, 400)
	call(t, h, "DELETE", path, nil, admin, 204)
	call(t, h, "DELETE", path, nil, admin, 204)
	call(t, h, "GET", menuPath, nil, guest, 401)
	guest = login(t, h, deliver, guestEmail)
	call(t, h, "GET", menuPath, nil, guest, 200)
}

func TestMenuInvitationRevocationAndLeaving(t *testing.T) {
	s, _, deliver := testStore(t, t.TempDir(), t.TempDir())
	h := s.Handler()
	admin := login(t, h, deliver, adminEmail)
	for _, email := range []string{guestEmail, extraEmail} {
		call(t, h, "POST", "/api/invitations", map[string]string{"email": email}, admin, 204)
		register(t, h, mailedToken(t, deliver, email), email)
	}
	owner := login(t, h, deliver, guestEmail)
	member := login(t, h, deliver, extraEmail)
	id := createTestMenu(t, h, owner, "Shared menu")
	other := createTestMenu(t, h, owner, "Other menu")
	path := "/api/menus/" + id
	otherPath := "/api/menus/" + other
	invite := map[string]string{"email": extraEmail}
	call(t, h, "POST", path+"/invitations", invite, owner, 204)
	first := map[string]string{"token": mailedToken(t, deliver, extraEmail)}
	call(t, h, "POST", path+"/invitations", invite, owner, 204)
	second := map[string]string{"token": mailedToken(t, deliver, extraEmail)}
	call(t, h, "POST", otherPath+"/invitations", invite, owner, 204)
	otherLink := map[string]string{"token": mailedToken(t, deliver, extraEmail)}
	revoke := path + "/invitations/revoke"
	call(t, h, "POST", revoke, invite, nil, 401)
	call(t, h, "POST", revoke, invite, member, 404)
	call(t, h, "POST", revoke, invite, admin, 404)
	call(t, h, "POST", revoke, invite, owner, 204)
	call(t, h, "POST", revoke, invite, owner, 204)
	for _, link := range []map[string]string{first, second} {
		call(t, h, "POST", "/api/access/accept", link, member, 404)
	}
	call(t, h, "POST", "/api/invitations/"+id+"/accept", nil, member, 404)
	call(t, h, "POST", "/api/access/accept", otherLink, member, 200)

	call(t, h, "POST", path+"/invitations", invite, owner, 204)
	joinedLink := map[string]string{"token": mailedToken(t, deliver, extraEmail)}
	call(t, h, "POST", "/api/invitations/"+id+"/accept", nil, member, 204)
	call(t, h, "GET", path, nil, member, 200)
	call(t, h, "DELETE", path+"/membership", nil, nil, 401)
	call(t, h, "DELETE", path+"/membership", nil, member, 204)
	call(t, h, "DELETE", path+"/membership", nil, member, 204)
	call(t, h, "GET", path, nil, member, 404)
	call(t, h, "GET", otherPath, nil, member, 200)
	call(t, h, "POST", "/api/access/accept", joinedLink, member, 404)
	if members := decode[[]menuMember](t, call(t, h, "GET", path+"/members", nil, owner, 200)); len(members) != 1 {
		t.Fatal("the member who left is still on the menu roster")
	}
}

func TestAdminRegistrationInvitations(t *testing.T) {
	dataDir := t.TempDir()
	s, _, deliver := testStore(t, dataDir, t.TempDir())
	h := s.Handler()
	const path = "/api/admin/invitations"
	const expiredEmail = "expired@example.test"
	admin := login(t, h, deliver, adminEmail)
	call(t, h, "POST", "/api/invitations", map[string]string{"email": guestEmail}, admin, 204)
	register(t, h, mailedToken(t, deliver, guestEmail), "Guest")
	guest := login(t, h, deliver, guestEmail)
	menuPath := "/api/menus/" + createTestMenu(t, h, admin, "Admin menu") + "/invitations"
	call(t, h, "POST", menuPath, map[string]string{"email": guestEmail}, admin, 204)
	mailedToken(t, deliver, guestEmail)

	extra := map[string]string{"email": extraEmail}
	call(t, h, "POST", "/api/invitations", extra, admin, 204)
	siteToken := mailedToken(t, deliver, extraEmail)
	call(t, h, "POST", menuPath, extra, admin, 204)
	menuToken := mailedToken(t, deliver, extraEmail)
	call(t, h, "POST", "/api/invitations", map[string]string{"email": expiredEmail}, admin, 204)
	mailedToken(t, deliver, expiredEmail)
	db, err := sql.Open("sqlite", filepath.Join(dataDir, "mynu.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec("UPDATE links SET expires = 0 WHERE email = ?", expiredEmail); err != nil {
		t.Fatal(err)
	}

	call(t, h, "GET", path, nil, nil, 401)
	call(t, h, "GET", path, nil, guest, 403)
	call(t, h, "POST", path+"/revoke", extra, nil, 401)
	call(t, h, "POST", path+"/revoke", extra, guest, 403)
	call(t, h, "POST", path+"/revoke", map[string]string{"email": "invalid"}, admin, 400)
	if got := decode[[]string](t, call(t, h, "GET", path, nil, admin, 200)); len(got) != 1 || got[0] != extraEmail {
		t.Fatal("expected one pending registration email")
	}

	call(t, h, "POST", path+"/revoke", extra, admin, 204)
	call(t, h, "POST", path+"/revoke", extra, admin, 204)
	if got := decode[[]string](t, call(t, h, "GET", path, nil, admin, 200)); len(got) != 0 {
		t.Fatal("revoked registration is still pending")
	}
	for _, token := range []string{siteToken, menuToken} {
		call(t, h, "POST", "/api/access/preview", map[string]string{"token": token}, nil, 404)
		call(t, h, "POST", "/api/access/accept", map[string]string{"token": token, "name": "Extra"}, nil, 404)
	}
	call(t, h, "POST", path+"/revoke", map[string]string{"email": guestEmail}, admin, 204)
	if got := decode[[]pendingMenu](t, call(t, h, "GET", "/api/invitations", nil, guest, 200)); len(got) != 1 {
		t.Fatal("revoking registration affected an existing user's menu invitation")
	}

	call(t, h, "POST", "/api/invitations", extra, admin, 204)
	register(t, h, mailedToken(t, deliver, extraEmail), "Extra")
	if got := decode[[]string](t, call(t, h, "GET", path, nil, admin, 200)); len(got) != 0 {
		t.Fatal("registered email still appears as pending")
	}
}

func TestMenuMemberAvatars(t *testing.T) {
	s, _, deliver := testStore(t, t.TempDir(), t.TempDir())
	h := s.Handler()
	admin := login(t, h, deliver, adminEmail)
	shared := createTestMenu(t, h, admin, "Shared menu")
	sharedPath := "/api/menus/" + shared
	privatePath := "/api/menus/" + createTestMenu(t, h, admin, "Private menu")
	call(t, h, "POST", sharedPath+"/invitations", map[string]string{"email": guestEmail}, admin, 204)
	register(t, h, mailedToken(t, deliver, guestEmail), "Guest")
	guest := login(t, h, deliver, guestEmail)

	var jpegBytes bytes.Buffer
	if err := jpeg.Encode(&jpegBytes, image.NewRGBA(image.Rect(0, 0, 12, 12)), nil); err != nil {
		t.Fatal(err)
	}
	photo := jpegBytes.Bytes()
	owner := decode[user](t, send(t, h, form(t, "PATCH", "/api/account", "Owner", photo), admin, 200))
	first := decode[user](t, send(t, h, form(t, "PATCH", "/api/account", "Guest", photo), guest, 200))
	if roster := decode[[]menuMember](t, call(t, h, "GET", sharedPath+"/members", nil, admin, 200)); len(roster) != 2 || roster[0].Avatar != owner.Avatar || roster[1].Avatar != first.Avatar {
		t.Fatal("roster did not return the current avatars")
	}
	firstPath := sharedPath + "/avatars/" + first.Avatar
	if res := call(t, h, "GET", firstPath, nil, admin, 200); !bytes.Equal(res.Body.Bytes(), photo) {
		t.Fatal("shared avatar did not return the uploaded JPEG")
	}
	ownerPath := sharedPath + "/avatars/" + owner.Avatar
	call(t, h, "GET", ownerPath, nil, guest, 200)
	call(t, h, "GET", firstPath, nil, nil, 401)
	call(t, h, "GET", privatePath+"/avatars/"+first.Avatar, nil, admin, 404)
	call(t, h, "GET", privatePath+"/avatars/"+owner.Avatar, nil, guest, 404)
	call(t, h, "GET", "/api/account/avatar/"+first.Avatar, nil, admin, 404)

	updated := decode[user](t, send(t, h, form(t, "PATCH", "/api/account", "Guest", photo), guest, 200))
	if roster := decode[[]menuMember](t, call(t, h, "GET", sharedPath+"/members", nil, admin, 200)); len(roster) != 2 || updated.Avatar == first.Avatar || roster[1].Avatar != updated.Avatar {
		t.Fatal("roster did not reflect the replaced avatar")
	}
	updatedPath := sharedPath + "/avatars/" + updated.Avatar
	call(t, h, "GET", updatedPath, nil, admin, 200)
	call(t, h, "GET", firstPath, nil, admin, 404)

	call(t, h, "POST", privatePath+"/invitations", map[string]string{"email": guestEmail}, admin, 204)
	mailedToken(t, deliver, guestEmail)
	if roster := decode[[]menuMember](t, call(t, h, "GET", privatePath+"/members", nil, admin, 200)); len(roster) != 2 || !roster[1].Pending || roster[1].Avatar != "" {
		t.Fatal("pending invitation exposed the invitee's avatar")
	}
	call(t, h, "GET", privatePath+"/avatars/"+updated.Avatar, nil, admin, 404)
	call(t, h, "GET", privatePath+"/avatars/"+owner.Avatar, nil, guest, 404)

	call(t, h, "DELETE", sharedPath+"/members/"+updated.ID, nil, admin, 204)
	call(t, h, "GET", updatedPath, nil, admin, 404)
	call(t, h, "GET", ownerPath, nil, guest, 404)
	call(t, h, "GET", "/api/account/avatar/"+updated.Avatar, nil, guest, 200)
}

func TestAccountProfileAndDeletion(t *testing.T) {
	photoDir := t.TempDir()
	s, _, deliver := testStore(t, t.TempDir(), photoDir)
	h := s.Handler()
	admin := login(t, h, deliver, adminEmail)
	adminMenu := "/api/menus/" + createTestMenu(t, h, admin, "Admin menu")
	call(t, h, "POST", adminMenu+"/invitations", map[string]string{"email": guestEmail}, admin, 204)
	register(t, h, mailedToken(t, deliver, guestEmail), "Guest")
	guest := login(t, h, deliver, guestEmail)
	guestMenu := "/api/menus/" + createTestMenu(t, h, guest, "Guest menu")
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
	menus := decode[[]menuInfo](t, call(t, h, "GET", "/api/menus", nil, admin, 200))
	if len(menus) != 1 || !menus[0].Owner {
		t.Fatal("the administrator should own the imported menu")
	}
	path := "/api/menus/" + menus[0].ID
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
