package feature_test

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	fhttp "github.com/arandu-io/framework/http"
	"github.com/arandu-io/framework/http/middleware"
	"github.com/arandu-io/framework/security"

	permission "github.com/hyz-is/arandu-permission"
)

// drawn is a renderer that keeps the data each view was handed, which is where
// a name either arrives or does not. The markup that draws it is held by the
// test that compiles the published views.
type drawn struct{ data map[string]any }

func (d drawn) Render(ctx context.Context, w http.ResponseWriter, status int, name string, data any) error {
	d.data[name] = data
	return layout{}.Render(ctx, w, status, name, data)
}

// named serves the panel with the configuration given and answers what each
// view was handed.
func named(t *testing.T, cfg permission.Config) (application, drawn) {
	t.Helper()

	handle, svc, admin := administered(t, administrator)
	sessions := security.NewSessionStore([]byte(appKey), time.Hour, false, security.NewMemoryBackend())
	module, err := permission.New(cfg, handle, sessions, nil)
	if err != nil {
		t.Fatalf("building the module: %v", err)
	}
	screens := drawn{data: map[string]any{}}
	router := fhttp.NewRouter().WithRenderer(screens)
	module.Routes(router.ForModule(module.Name()))
	csrf := security.NewCSRF([]byte(appKey), time.Hour).Secure(false)
	return application{
		handler:  middleware.CSRFProtect(csrf, sessions.IDFromRequest)(router),
		sessions: sessions,
		svc:      svc,
		admin:    admin,
	}, screens
}

// peopleOf reads the People field of whatever page data a view was handed.
func peopleOf(t *testing.T, screens drawn, view string) permission.People {
	t.Helper()
	data, ok := screens.data[view]
	if !ok {
		t.Fatalf("%s was not drawn", view)
	}
	return reflect.ValueOf(data).FieldByName("People").Interface().(permission.People)
}

// TestEveryScreenThatNamesSomebodyCarriesWhoTheyAre holds Config.People on the
// four screens that draw an identifier: each asks once, for the identifiers it
// draws, as the person reading, and hands the answer to its view.
func TestEveryScreenThatNamesSomebodyCarriesWhoTheyAre(t *testing.T) {
	t.Parallel()

	type question struct {
		actor security.Subject
		ids   []string
	}
	var asked []question
	cfg := settings()
	cfg.People = func(_ context.Context, actor security.Subject, ids []string) (map[string]permission.Person, error) {
		asked = append(asked, question{actor, slices.Clone(ids)})
		return map[string]permission.Person{administrator: {Name: "Maria Souza", Email: "maria@example.com"}}, nil
	}
	app, screens := named(t, cfg)
	session := app.signIn(t, administrator)

	page, err := app.svc.ListGroups(context.Background(), app.admin, permission.GroupListQuery{Limit: 100})
	if err != nil || len(page.Items) == 0 {
		t.Fatalf("reading the seeded group: %v (%d found)", err, len(page.Items))
	}
	group := permission.DefaultPrefix + "/groups/" + page.Items[0].ID
	token := app.screen(t, session)

	for _, screen := range []struct {
		view, method, target string
		form                 url.Values
		ids                  []string
	}{
		{permission.ViewMembers, http.MethodGet, permission.DefaultPrefix + "/users", nil, []string{administrator}},
		{permission.ViewMember, http.MethodGet, permission.DefaultPrefix + "/users/" + administrator, nil, []string{administrator}},
		{permission.ViewGroupsShow, http.MethodGet, group, nil, []string{administrator}},
		{permission.ViewSummary, http.MethodPost, group + "/summary", url.Values{"_token": {token}, "kind": {"members"}, "value": {"user-9"}}, []string{"user-9", administrator}},
	} {
		asked = nil
		rec := app.visit(t, screen.method, screen.target, screen.form, session, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s answered %d: %s", screen.target, rec.Code, rec.Body)
		}
		if len(asked) != 1 || !slices.Equal(asked[0].ids, screen.ids) {
			t.Errorf("%s asked who %+v are, want one question about %v", screen.view, asked, screen.ids)
		} else if asked[0].actor.ID != administrator || asked[0].actor.Tenant != "acme" {
			t.Errorf("%s asked as %+v, want the subject of the session", screen.view, asked[0].actor)
		}
		people := peopleOf(t, screens, screen.view)
		if got := people.Label(administrator); got != "Maria Souza" {
			t.Errorf("%s names the person %q, want the application's name", screen.view, got)
		}
		if got := people.Detail(administrator); got != "maria@example.com" {
			t.Errorf("%s draws %q under the name, want the e-mail", screen.view, got)
		}
		if got := people.Label("user-9"); got != "user-9" {
			t.Errorf("%s names somebody the application did not know %q, want the identifier", screen.view, got)
		}
	}

	// Nobody who may not read the panel gets as far as a name.
	asked = nil
	if rec := app.visit(t, http.MethodGet, permission.DefaultPrefix+"/users", nil, app.signIn(t, "user-9"), nil); rec.Code != http.StatusForbidden {
		t.Errorf("the listing answered somebody without the permission %d, want %d", rec.Code, http.StatusForbidden)
	}
	if len(asked) != 0 {
		t.Errorf("a refused request asked who %+v are", asked)
	}
}

// TestTheScreensStillAnswerWhenNobodyIsNamed holds the two ways there is no
// name: no read configured, and one that fails. A panel that administers access
// keeps working in both, with identifiers.
func TestTheScreensStillAnswerWhenNobodyIsNamed(t *testing.T) {
	t.Parallel()

	failing := settings()
	failing.People = func(context.Context, security.Subject, []string) (map[string]permission.Person, error) {
		return map[string]permission.Person{administrator: {Name: "half an answer"}}, errors.New("the directory is down")
	}
	for name, cfg := range map[string]permission.Config{"no read": settings(), "a failing read": failing} {
		app, screens := named(t, cfg)
		rec := app.visit(t, http.MethodGet, permission.DefaultPrefix+"/users", nil, app.signIn(t, administrator), nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("with %s the listing answered %d: %s", name, rec.Code, rec.Body)
		}
		if got := peopleOf(t, screens, permission.ViewMembers).Label(administrator); got != administrator {
			t.Errorf("with %s the person reads as %q, want the identifier", name, got)
		}
	}
}

// TestTheSummaryReadsPermissionsByTheirLabel holds the sentence somebody reads
// before approving a change: the label the application's catalogue gives the
// permission, as on every other screen, and not its identifier.
func TestTheSummaryReadsPermissionsByTheirLabel(t *testing.T) {
	t.Parallel()

	cfg := settings()
	app, screens := named(t, cfg)
	session := app.signIn(t, administrator)
	rec := app.visit(t, http.MethodPost, permission.DefaultPrefix+"/users/user-9/summary",
		url.Values{"_token": {app.screen(t, session)}, "value": {string(permission.PermissionView)}}, session, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("the summary answered %d: %s", rec.Code, rec.Body)
	}
	summary := screens.data[permission.ViewSummary].(permission.SummaryPageData)
	got := summary.Label(string(permission.PermissionView))
	if want := summary.Labels.Action(permission.PermissionView); got != want || strings.Contains(got, "permission.") {
		t.Errorf("the summary reads the permission as %q, want its label %q", got, want)
	}
}

// TestAPersonIsNamedByTheBestTheApplicationKnows holds the order a name falls
// back in, and that the e-mail is never drawn twice.
func TestAPersonIsNamedByTheBestTheApplicationKnows(t *testing.T) {
	t.Parallel()

	people := permission.People{
		"both":  {Name: "Ana", Email: "ana@example.com"},
		"name":  {Name: "Ana"},
		"email": {Email: "ana@example.com"},
		"empty": {},
	}
	for id, want := range map[string][2]string{
		"both":    {"Ana", "ana@example.com"},
		"name":    {"Ana", ""},
		"email":   {"ana@example.com", ""},
		"empty":   {"empty", ""},
		"unknown": {"unknown", ""},
	} {
		if got := [2]string{people.Label(id), people.Detail(id)}; got != want {
			t.Errorf("%s reads as %v, want %v", id, got, want)
		}
		if got := people.Named(id); got != (want[0] != id) {
			t.Errorf("Named(%s) = %t", id, got)
		}
	}
	if got := permission.People(nil).Label("user-1"); got != "user-1" {
		t.Errorf("with nobody named the person reads as %q", got)
	}
}
