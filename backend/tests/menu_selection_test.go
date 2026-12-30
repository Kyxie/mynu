package tests

import (
	"net/http"
	"slices"
	"testing"

	"github.com/kyxie/mynu/internal/model"
)

func TestCurrentMenuSelection(t *testing.T) {
	dataDir, photoDir := t.TempDir(), t.TempDir()
	s, _, deliver := testStore(t, dataDir, photoDir)
	h := s.Handler()
	owner := login(t, h, deliver, adminEmail)
	const path = "/api/menus/current"
	read := func(actor *http.Cookie, selected string, ids ...string) {
		t.Helper()
		state := decode[model.MenuSelection](t, call(t, h, "GET", path, nil, actor, 200))
		menuID := ""
		if state.MenuID != nil {
			menuID = *state.MenuID
		}
		var available []string
		for _, menu := range state.Menus {
			available = append(available, menu.ID)
		}
		if menuID != selected || state.Menus == nil || !slices.Equal(available, ids) {
			t.Fatalf("current menu %q with available %v, want %q with available %v", menuID, available, selected, ids)
		}
	}
	selectMenu := func(actor *http.Cookie, id string, status int) {
		t.Helper()
		call(t, h, "PUT", path, map[string]string{"menuId": id}, actor, status)
	}

	call(t, h, "GET", path, nil, nil, 401)
	read(owner, "")
	shared := createTestMenu(t, h, owner, "Shared")
	private := createTestMenu(t, h, owner, "Private")
	read(owner, private, shared, private)
	sharedPath := "/api/menus/" + shared
	inviteGuest := map[string]string{"email": guestEmail}
	call(t, h, "POST", sharedPath+"/invitations", inviteGuest, owner, 204)
	register(t, h, mailedToken(t, deliver, guestEmail), "Guest")
	guest := login(t, h, deliver, guestEmail)
	read(guest, shared, shared)
	personal := createTestMenu(t, h, guest, "Personal")
	read(guest, personal, personal, shared)
	selectMenu(guest, shared, 204)
	selectMenu(guest, private, 404)
	selectMenu(guest, "", 400)
	read(guest, shared, personal, shared)
	read(owner, private, shared, private)

	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, _, deliver = testStore(t, dataDir, photoDir)
	h = s.Handler()
	guest = login(t, h, deliver, guestEmail)
	read(guest, shared, personal, shared)
	member := decode[user](t, call(t, h, "GET", "/api/account", nil, guest, 200))
	call(t, h, "DELETE", sharedPath+"/members/"+member.ID, nil, owner, 204)
	read(guest, personal, personal)

	call(t, h, "POST", sharedPath+"/invitations", inviteGuest, owner, 204)
	_ = mailedToken(t, deliver, guestEmail)
	call(t, h, "POST", "/api/invitations/"+shared+"/accept", nil, guest, 204)
	read(guest, shared, personal, shared)
	call(t, h, "DELETE", sharedPath+"/membership", nil, guest, 204)
	read(guest, personal, personal)

	call(t, h, "POST", sharedPath+"/invitations", inviteGuest, owner, 204)
	token := mailedToken(t, deliver, guestEmail)
	call(t, h, "POST", "/api/access/accept", map[string]string{"token": token}, guest, 200)
	read(guest, shared, personal, shared)
	call(t, h, "DELETE", sharedPath, nil, owner, 200)
	read(guest, personal, personal)
	call(t, h, "DELETE", "/api/menus/"+personal, nil, guest, 200)
	read(guest, "")
}
