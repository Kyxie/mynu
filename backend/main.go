package mynu

import (
	"embed"
	"io/fs"
	"net/http"
	"os"

	"github.com/kyxie/mynu/auth"
	"github.com/kyxie/mynu/internal/db"
	"github.com/kyxie/mynu/internal/httpapi"
	"github.com/kyxie/mynu/internal/service"
)

//go:embed static
var web embed.FS

type Store struct {
	db      *db.DB
	handler http.Handler
}

func Open(dataDir, photoDir string, config Config) (*Store, error) {
	cover, err := service.NewCoverGenerator(config.ImageProvider, config.ImageAPIBaseURL, config.ImageAPIKey, config.ImageModel)
	if err != nil {
		return nil, err
	}
	pushSubject := config.Origin
	if !config.Secure {
		pushSubject = config.AdminEmail
	}
	push, err := service.NewPush(config.VAPIDPublicKey, config.VAPIDPrivateKey, pushSubject)
	if err != nil {
		return nil, err
	}
	for _, dir := range []string{dataDir, photoDir} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return nil, err
		}
	}
	database, err := db.Open(dataDir)
	if err != nil {
		return nil, err
	}
	app := service.New(database, photoDir, config.Origin, config.SendMail, push)
	authentication, err := auth.New(database.DB, auth.Config{
		CookieName: "mynu_session", Secure: config.Secure, SendLoginCode: app.SendLoginCode,
	})
	if err == nil {
		err = database.Init()
	}
	if err == nil {
		err = app.InitializeAdmin(config.AdminEmail, dataDir)
	}
	if err != nil {
		database.Close()
		return nil, err
	}
	assets, err := fs.Sub(web, "static")
	if err != nil {
		database.Close()
		return nil, err
	}
	return &Store{db: database, handler: httpapi.Handler(app, authentication, assets, cover)}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) Handler() http.Handler { return s.handler }
