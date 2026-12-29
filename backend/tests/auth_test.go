package tests

import (
	"bytes"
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
)

const adminEmail = "admin@example.test"
const guestEmail = "guest@example.test"
const extraEmail = "extra@example.test"

type sentMail struct{ recipient, body string }

func testStore(t *testing.T, dataDir, photoDir string) (*mynu.Store, mynu.Config, <-chan sentMail) {
	t.Helper()
	deliver := make(chan sentMail, 20)
	c := mynu.Config{
		AdminEmail: adminEmail,
		Origin:     "https://menu.example.test",
		Secure:     true,
		SendMail: func(to, _, body string) error {
			deliver <- sentMail{to, body}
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
		token := regexp.MustCompile(`https://menu\.example\.test/#access/([0-9a-f]{64})`).FindStringSubmatch(message.body)
		if token == nil {
			t.Fatal("missing email link")
		}
		return token[1]
	case <-time.After(time.Second):
		t.Fatal("missing email")
	}
	return ""
}

func accept(t *testing.T, h http.Handler, token, name string) *http.Cookie {
	t.Helper()
	res := call(t, h, "POST", "/api/access/accept", map[string]string{"token": token, "name": name}, nil, 200)
	cookies := res.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].Secure || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteLaxMode {
		t.Fatal("missing or unsafe session cookie")
	}
	return cookies[0]
}

func registerAdmin(t *testing.T, h http.Handler, deliver <-chan sentMail) *http.Cookie {
	t.Helper()
	call(t, h, "POST", "/api/sign-in", map[string]string{"email": adminEmail}, nil, 202)
	return accept(t, h, mailedToken(t, deliver, adminEmail), "Administrator")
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
	admin := registerAdmin(t, h, deliver)
	if !decode[user](t, call(t, h, "GET", "/api/account", nil, admin, 200)).Admin {
		t.Fatal("configured administrator is not an admin")
	}
	call(t, h, "POST", "/api/sign-in", map[string]string{"email": guestEmail}, nil, 202)
	select {
	case <-deliver:
		t.Fatal("sent a sign-in link without an invitation")
	default:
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
	guest := accept(t, h, token, "Guest")
	call(t, h, "POST", "/api/access/accept", body, nil, 404)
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
	extraMenuToken := mailedToken(t, deliver, extraEmail)
	extra := accept(t, h, siteInvite, "Extra")
	pending := decode[[]pendingMenu](t, call(t, h, "GET", "/api/invitations", nil, extra, 200))
	if len(pending) != 1 || pending[0].ID != menus[0].ID {
		t.Fatal("pending invitations are incorrect")
	}
	call(t, h, "POST", "/api/invitations/"+menus[0].ID+"/accept", nil, extra, 204)
	call(t, h, "GET", guestPath, nil, extra, 200)
	call(t, h, "POST", "/api/access/preview", map[string]string{"token": extraMenuToken}, extra, 404)

	call(t, h, "DELETE", sharedPath+"/members/"+guestAccount.ID, nil, admin, 204)
	call(t, h, "GET", sharedPath, nil, guest, 404)
	call(t, h, "GET", "/api/photos/"+publicDish.ID, nil, guest, 404)
	call(t, h, "POST", "/api/sign-out", nil, admin, 204)
	call(t, h, "GET", "/api/account", nil, admin, 401)
}

func TestDeletingLastMenuCreatesPrivateReplacement(t *testing.T) {
	s, _, deliver := testStore(t, t.TempDir(), t.TempDir())
	h := s.Handler()
	admin := registerAdmin(t, h, deliver)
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

func TestLegacyMenuMigration(t *testing.T) {
	dataDir, photoDir := t.TempDir(), t.TempDir()
	s, _, deliver := testStore(t, dataDir, photoDir)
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
	h := s.Handler()
	admin := registerAdmin(t, h, deliver)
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
			From, Subject, Text string
			To                  []string
		}
		err := json.NewDecoder(r.Body).Decode(&payload)
		if r.Method != "POST" || r.URL.Path != "/emails" || r.Header.Get("Authorization") != "Bearer test-key" ||
			err != nil || len(payload.To) != 1 || payload.To[0] != guestEmail ||
			payload.From != "Mynu <sender@example.test>" || payload.Subject != "Invitation" || !strings.Contains(payload.Text, "#access/") {
			t.Error("unexpected Resend request")
			w.WriteHeader(400)
			return
		}
		w.WriteHeader(200)
	}))
	defer server.Close()
	mail := mynu.ResendMailer(server.URL+"/emails", "test-key", "Mynu <sender@example.test>")
	if err := mail(guestEmail, "Invitation", "https://menu.example.test/#access/example"); err != nil {
		t.Fatal(err)
	}
}
