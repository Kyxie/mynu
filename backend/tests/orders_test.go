package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/kyxie/mynu/internal/model"
)

func inviteOrderMember(t *testing.T, h http.Handler, deliver <-chan sentMail, menuID string, owner *http.Cookie, email, name string) *http.Cookie {
	t.Helper()
	call(t, h, "POST", "/api/menus/"+menuID+"/invitations", map[string]string{"email": email}, owner, 204)
	register(t, h, mailedToken(t, deliver, email), name)
	return login(t, h, deliver, email)
}

func changeOrder(t *testing.T, h http.Handler, method, path string, actor *http.Cookie, status int) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, path, bytes.NewBufferString(`{"offsetMinutes":240}`))
	return send(t, h, r, actor, status)
}

func TestDishOrders(t *testing.T) {
	s, _, deliver := testStore(t, t.TempDir(), t.TempDir())
	h := s.Handler()
	owner := login(t, h, deliver, adminEmail)
	id := createTestMenu(t, h, owner, "Dinner Club")
	path := "/api/menus/" + id
	guest := inviteOrderMember(t, h, deliver, id, owner, guestEmail, "Guest")
	extra := inviteOrderMember(t, h, deliver, id, owner, extraEmail, "Extra")
	dish := decode[model.Menu](t, send(t, h, form(t, "POST", path+"/dishes", "Soup", nil), owner, 200)).Dishes[0]
	other := createTestMenu(t, h, owner, "Other")
	foreignDish := decode[model.Menu](t, send(t, h, form(t, "POST", "/api/menus/"+other+"/dishes", "Rice", nil), owner, 200)).Dishes[0]
	date := "2099-04-12"
	order := path + "/orders/" + date + "/dinner/" + dish.ID
	plan := path + "/meals/" + date + "/dinner/" + dish.ID
	call(t, h, "PUT", plan, nil, owner, 200)

	changeOrder(t, h, "PUT", order, nil, 401)
	changeOrder(t, h, "PUT", order, owner, 404)
	changeOrder(t, h, "PUT", path+"/orders/2000-04-12/dinner/"+dish.ID, guest, 400)
	changeOrder(t, h, "PUT", path+"/orders/"+date+"/brunch/"+dish.ID, guest, 400)
	changeOrder(t, h, "PUT", path+"/orders/"+date+"/dinner/"+foreignDish.ID, guest, 404)
	call(t, h, "PUT", plan, nil, guest, 404)
	changeOrder(t, h, "PUT", order, guest, 200)
	changeOrder(t, h, "PUT", order, guest, 200)
	changeOrder(t, h, "PUT", order, extra, 200)
	data := decode[model.MenuSnapshot](t, call(t, h, "GET", path, nil, owner, 200))
	if len(data.Meals) != 1 || len(data.Orders) != 2 || data.Orders[0].Name != "Guest" || data.Orders[1].Name != "Extra" {
		t.Fatalf("expected both members' orders alongside the plan: %+v", data)
	}
	summary := decode[model.MenuSummary](t, call(t, h, "GET", path+"/summary", nil, owner, 200))
	if len(summary.Meals) != 1 {
		t.Fatalf("orders affected meal statistics: %+v", summary)
	}

	changeOrder(t, h, "DELETE", order, guest, 200)
	data = decode[model.MenuSnapshot](t, changeOrder(t, h, "DELETE", order, guest, 200))
	if len(data.Orders) != 1 || data.Orders[0].Name != "Extra" || len(data.Meals) != 1 {
		t.Fatalf("cancel affected another member or the meal: %+v", data)
	}

	member := decode[user](t, call(t, h, "GET", "/api/account", nil, guest, 200))
	permissions, err := json.Marshal(model.MenuPermissions{EditMenu: true})
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest("PUT", path+"/members/"+member.ID+"/permissions", bytes.NewReader(permissions))
	send(t, h, r, owner, 204)
	data = decode[model.MenuSnapshot](t, call(t, h, "GET", path, nil, guest, 200))
	if len(data.Orders) != 0 {
		t.Fatal("orders were visible without calendar permission")
	}
	changeOrder(t, h, "PUT", order, guest, 404)
	changeOrder(t, h, "DELETE", order, guest, 404)

	call(t, h, "DELETE", path+"/membership", nil, extra, 204)
	data = decode[model.MenuSnapshot](t, call(t, h, "GET", path, nil, owner, 200))
	if len(data.Orders) != 0 || len(data.Meals) != 1 {
		t.Fatal("leaving did not remove the member's orders")
	}
}
