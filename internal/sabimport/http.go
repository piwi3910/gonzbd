package sabimport

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/piwi3910/gonzo/internal/clientimport"
)

// Client is the id of this import in /api/v1/import/{client}/....
const Client = "sabnzbd"

// Routes registers this importer's API at /api/v1/import/sabnzbd/*, served by
// the shared flow. The caller applies authentication, which includes CSRF
// protection for the POST routes. The server also routes the generic
// /api/v1/import/{client}/... calls through the clientimport.Hub, where this
// importer is registered as "sabnzbd".
func (im *Importer) Routes(mux interface {
	Handle(pattern string, h http.Handler)
}) {
	hub := clientimport.NewHub(im.o.Logger)
	hub.Register(Client, im.Engine())
	hub.RoutesFor(mux, Client)
}

// Engine returns the importer as a clientimport.Engine, which is how the
// shared routes drive it. The flow and its answers are the importer's own.
func (im *Importer) Engine() clientimport.Engine { return engine{im} }

type engine struct{ im *Importer }

// PlainErrors keeps the importer's error answers as they always were: the
// text alone, without the codes the newer clients carry.
func (engine) PlainErrors() bool { return true }

// MaxFile bounds an uploaded sabnzbd.ini; real files are a few KiB.
func (engine) MaxFile() int64 { return maxIniSize }

func (e engine) Preview(ctx context.Context, file []byte) (any, error) {
	_, pv, err := e.im.Preview(ctx, file)
	if err != nil {
		return nil, mapErr(err)
	}
	return pv, nil
}

type applyBody struct {
	Token string `json:"token"`
	Choices
}

func (e engine) Apply(ctx context.Context, body json.RawMessage) (any, error) {
	var b applyBody
	if err := json.Unmarshal(body, &b); err != nil {
		return nil, clientimport.NewProblem(http.StatusBadRequest, "", "the request body is not valid JSON", nil)
	}
	res, err := e.im.Apply(ctx, b.Token, b.Choices)
	if err != nil {
		return nil, mapErr(err)
	}
	return res, nil
}

func (e engine) Cancel(_ context.Context, token string) error {
	if !e.im.Cancel(token) {
		return mapErr(ErrUnknownToken)
	}
	return nil
}

func (e engine) Rollback(ctx context.Context, id string) (any, error) {
	res, err := e.im.Rollback(ctx, id)
	if err != nil {
		return nil, mapErr(err)
	}
	return res, nil
}

func (e engine) Last(ctx context.Context) (any, error) {
	rec, err := e.im.Last(ctx)
	if err != nil {
		return nil, mapErr(err)
	}
	return map[string]any{"last": rec, "rollback_available": rec != nil && rec.RollbackAvailable}, nil
}

// mapErr gives the importer's errors the status the API answers them with;
// the text stays the importer's own.
func mapErr(err error) error {
	switch {
	case errors.Is(err, ErrUnknownToken), errors.Is(err, ErrNoImport):
		return clientimport.Wrap(err, http.StatusNotFound, "")
	case errors.Is(err, ErrBadChoice):
		return clientimport.Wrap(err, http.StatusBadRequest, "")
	case errors.Is(err, ErrNotLatest), errors.Is(err, ErrAlreadyRolledBack), errors.Is(err, ErrNoSnapshot):
		return clientimport.Wrap(err, http.StatusConflict, "")
	case errors.Is(err, ErrNotSabIni):
		return clientimport.Wrap(err, http.StatusUnprocessableEntity, "")
	}
	return err
}
