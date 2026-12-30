package tests

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/kyxie/mynu/internal/model"
)

func TestMenuMemberPermissions(t *testing.T) {
	dataDir, photoDir := t.TempDir(), t.TempDir()
	s, _, deliver := testStore(t, dataDir, photoDir)
	h := s.Handler()
	owner := login(t, h, deliver, adminEmail)
	id := createTestMenu(t, h, owner, "Shared")
	path := "/api/menus/" + id
	inviteGuest := map[string]string{"email": guestEmail}
	call(t, h, "POST", path+"/invitations", inviteGuest, owner, 204)
	register(t, h, mailedToken(t, deliver, guestEmail), "Guest")
	guest := login(t, h, deliver, guestEmail)
	member := decode[user](t, call(t, h, "GET", "/api/account", nil, guest, 200))
	dishes := decode[model.Menu](t, send(t, h, form(t, "POST", path+"/dishes", "Soup", nil,
		meal{Date: "2026-12-29", Slot: "dinner"}), owner, 200)).Dishes
	dishPath := path + "/dishes/" + dishes[0].ID
	mealPath := path + "/meals/2026-12-29/dinner/" + dishes[0].ID

	// Reopen a database with memberships from before permission overrides existed.
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	conn, err := sql.Open("sqlite", filepath.Join(dataDir, "mynu.db"))
	if err != nil {
		t.Fatal(err)
	}
	_, dropErr := conn.Exec("DROP TABLE member_permissions")
	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}
	if dropErr != nil {
		t.Fatal(dropErr)
	}
	s, _, deliver = testStore(t, dataDir, photoDir)
	h = s.Handler()
	defaults := model.MenuPermissions{ViewSummary: true, ViewCalendar: true}
	data := decode[model.MenuSnapshot](t, call(t, h, "GET", path, nil, guest, 200))
	if data.Permissions != defaults || len(data.Meals) != 1 || data.Dishes[0].CreatedAt != nil {
		t.Fatalf("unexpected default access: %+v", data)
	}
	summary := decode[model.MenuSummary](t, call(t, h, "GET", path+"/summary", nil, guest, 200))
	if len(summary.Dishes) != 1 || summary.Dishes[0].CreatedAt != *dishes[0].CreatedAt ||
		len(summary.Meals) != 1 || summary.Meals[0] != (model.SummaryMeal{Date: "2026-12-29", Slot: "dinner"}) {
		t.Fatalf("unexpected shared summary: %+v", summary)
	}
	roster := decode[[]model.Member](t, call(t, h, "GET", path+"/members", nil, owner, 200))
	if len(roster) != 2 || roster[1].ID != member.ID || roster[1].Permissions == nil || *roster[1].Permissions != defaults {
		t.Fatalf("unexpected owner roster: %+v", roster)
	}

	save := func(p model.MenuPermissions, memberID string, actor *http.Cookie, status int) {
		t.Helper()
		raw, err := json.Marshal(p)
		if err != nil {
			t.Fatal(err)
		}
		send(t, h, httptest.NewRequest("PUT", path+"/members/"+memberID+"/permissions", bytes.NewReader(raw)), actor, status)
	}
	granted := model.MenuPermissions{ViewSummary: true, InviteMembers: true, EditMenu: true}
	save(granted, member.ID, guest, 404)
	save(granted, roster[0].ID, owner, 404)
	save(granted, member.ID, owner, 204)
	menus := decode[[]model.MenuInfo](t, call(t, h, "GET", "/api/menus", nil, guest, 200))
	if len(menus) != 1 || menus[0].Permissions != granted {
		t.Fatalf("menu list did not return the saved permissions: %+v", menus)
	}
	call(t, h, "GET", path+"/summary", nil, guest, 200)
	data = decode[model.MenuSnapshot](t, call(t, h, "GET", path, nil, guest, 200))
	if data.Permissions != granted || len(data.Meals) != 0 {
		t.Fatalf("the calendar switch did not hide the calendar: %+v", data)
	}
	call(t, h, "PATCH", path, map[string]string{"name": "Renamed"}, guest, 200)
	send(t, h, form(t, "PATCH", dishPath, "Noodles", nil), guest, 200)
	send(t, h, form(t, "POST", path+"/dishes", "Salad", nil, meal{Date: "2026-12-29", Slot: "lunch"}), guest, 404)
	call(t, h, "DELETE", mealPath, nil, guest, 404)
	call(t, h, "DELETE", path, nil, guest, 404)
	call(t, h, "POST", path+"/invitations", map[string]string{"email": adminEmail}, guest, 409)
	extra := map[string]string{"email": extraEmail}
	call(t, h, "POST", path+"/invitations", extra, guest, 403)
	call(t, h, "POST", "/api/invitations", extra, owner, 204)
	register(t, h, mailedToken(t, deliver, extraEmail), "Extra")
	call(t, h, "POST", path+"/invitations", extra, guest, 204)
	_ = mailedToken(t, deliver, extraEmail)

	save(model.MenuPermissions{ViewCalendar: true, EditMenu: true}, member.ID, owner, 204)
	call(t, h, "GET", path+"/summary", nil, guest, 404)
	call(t, h, "DELETE", mealPath, nil, guest, 200)
	call(t, h, "POST", path+"/invitations", extra, guest, 404)
	call(t, h, "GET", path+"/summary", nil, owner, 200)
	save(model.MenuPermissions{}, member.ID, owner, 204)
	send(t, h, form(t, "PATCH", dishPath, "Blocked", nil), guest, 404)
	call(t, h, "DELETE", path+"/membership", nil, guest, 204)
	call(t, h, "POST", path+"/invitations", inviteGuest, owner, 204)
	call(t, h, "POST", "/api/invitations/"+id+"/accept", nil, guest, 204)
	data = decode[model.MenuSnapshot](t, call(t, h, "GET", path, nil, guest, 200))
	if data.Permissions != defaults {
		t.Fatalf("rejoining reused permissions from the former membership: %+v", data.Permissions)
	}
}
