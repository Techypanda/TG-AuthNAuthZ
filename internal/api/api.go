package api

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"techytechster.com/gamesauthnauthz/internal/db"
	"techytechster.com/gamesauthnauthz/internal/endpoints/v1/ping"
	"techytechster.com/gamesauthnauthz/pkg/iapi"
	"techytechster.com/gamesauthnauthz/pkg/idb"
	"techytechster.com/gamesauthnauthz/pkg/iendpoint"
)

type api struct {
	fiberInstance *fiber.App
	dbInstance    idb.IDB
}

// Serve starts the Fiber instance and listens on the specified port.
func (a *api) Serve() error {
	// TODO: port cfg
	return a.fiberInstance.Listen(":3000")
}

func (a *api) addStatic() {
	a.fiberInstance.Static("/static", "static")
}

// addEndpoint adds a new endpoint to the Fiber instance.
func (a *api) addEndpoint(e iendpoint.IEndpoint) {
	a.fiberInstance.Add(e.Method(), e.Path(), e.Handler())
}

func (a *api) Close() {
	a.dbInstance.Close()
}

var errFailedToCreateAPI = errors.New("failed to create API instance")

// New creates a new instance of the API with the necessary endpoints and configurations.
func New() (iapi.IAPI, error) {
	dbInstance, err := db.New()
	if err != nil {
		return nil, errors.Join(errFailedToCreateAPI, err)
	}
	app := api{
		fiberInstance: fiber.New(),
		dbInstance:    dbInstance,
	}
	app.addStatic()
	app.addEndpoint(ping.New())
	return &app, nil
}
