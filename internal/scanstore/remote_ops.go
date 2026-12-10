package scanstore

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strconv"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/media"
)

var _ Store = (*Remote)(nil)

func lib(id uuid.UUID, tail string) string { return "/scanner/libraries/" + id.String() + tail }

func job(id int64, tail string) string { return "/scanner/jobs/" + strconv.FormatInt(id, 10) + tail }

func (r *Remote) Claim(ctx context.Context) (*apitypes.ScannerClaim, error) {
	var c apitypes.ScannerClaim
	code, err := r.do(ctx, http.MethodPost, "/scanner/claim", nil, nil, &c)
	if err != nil || code == http.StatusNoContent {
		return nil, err
	}
	return &c, nil
}

func (r *Remote) Heartbeat(ctx context.Context, id int64, p apitypes.ScannerProgress) error {
	_, err := r.do(ctx, http.MethodPost, job(id, "/heartbeat"), nil, p, nil)
	return err
}

func (r *Remote) Finish(ctx context.Context, id int64, f apitypes.ScannerFinish) error {
	_, err := r.do(ctx, http.MethodPost, job(id, "/finish"), nil, f, nil)
	return err
}

func (r *Remote) Library(ctx context.Context, id uuid.UUID) (apitypes.ScannerLibrary, error) {
	var out apitypes.ScannerLibrary
	_, err := r.do(ctx, http.MethodGet, lib(id, ""), nil, nil, &out)
	return out, err
}

func (r *Remote) Items(ctx context.Context, id uuid.UUID) ([]apitypes.ScannerItemState, error) {
	var out apitypes.ScannerItemStates
	_, err := r.do(ctx, http.MethodGet, lib(id, "/items"), nil, nil, &out)
	return out.Items, err
}

func (r *Remote) Extras(ctx context.Context, id uuid.UUID) ([]apitypes.ScannerExtraState, error) {
	var out apitypes.ScannerExtraStates
	_, err := r.do(ctx, http.MethodGet, lib(id, "/extras"), nil, nil, &out)
	return out.Extras, err
}

func (r *Remote) Owners(ctx context.Context, id uuid.UUID, kind media.ItemKind) ([]apitypes.ScannerOwner, error) {
	var out apitypes.ScannerOwners
	q := url.Values{"kind": {string(kind)}}
	_, err := r.do(ctx, http.MethodGet, lib(id, "/owners"), q, nil, &out)
	return out.Owners, err
}

func (r *Remote) NfoStates(ctx context.Context, id uuid.UUID, keys []string) ([]apitypes.ScannerNfoState, error) {
	var out apitypes.ScannerNfoStates
	_, err := r.do(ctx, http.MethodPost, lib(id, "/nfo-state"), nil, apitypes.ScannerKeys{Keys: keys}, &out)
	return out.Items, err
}

func (r *Remote) VideoNames(ctx context.Context, id uuid.UUID) ([]apitypes.ScannerVideoName, error) {
	var out apitypes.ScannerVideoNames
	_, err := r.do(ctx, http.MethodGet, lib(id, "/video-names"), nil, nil, &out)
	return out.Videos, err
}

func (r *Remote) WithoutPoster(ctx context.Context, id uuid.UUID) ([]apitypes.ScannerPosterCandidate, error) {
	var out apitypes.ScannerPosterCandidates
	_, err := r.do(ctx, http.MethodGet, lib(id, "/videos-without-poster"), nil, nil, &out)
	return out.Videos, err
}

func (r *Remote) ids(ctx context.Context, id uuid.UUID, tail string, in []uuid.UUID) ([]uuid.UUID, error) {
	var out apitypes.ScannerIds
	_, err := r.do(ctx, http.MethodPost, lib(id, tail), nil, apitypes.ScannerIds{Ids: in}, &out)
	return out.Ids, err
}

func (r *Remote) WithoutCover(ctx context.Context, id uuid.UUID, ids []uuid.UUID) ([]uuid.UUID, error) {
	return r.ids(ctx, id, "/albums-without-cover", ids)
}

func (r *Remote) TrackGroups(ctx context.Context, id uuid.UUID, tracks []uuid.UUID) ([]uuid.UUID, error) {
	return r.ids(ctx, id, "/track-groups", tracks)
}

func (r *Remote) WriteBatch(ctx context.Context, id uuid.UUID, b apitypes.ScannerBatch) (map[string]uuid.UUID, error) {
	var out apitypes.ScannerBatchResult
	_, err := r.do(ctx, http.MethodPost, lib(id, "/batch"), nil, b, &out)
	return out.FolderIds, err
}

func (r *Remote) WriteExtras(ctx context.Context, id uuid.UUID, w apitypes.ScannerExtraWrite) error {
	_, err := r.do(ctx, http.MethodPost, lib(id, "/extras"), nil, w, nil)
	return err
}

func (r *Remote) Remove(ctx context.Context, id uuid.UUID, rm apitypes.ScannerRemove) (int64, error) {
	var out apitypes.ScannerRemoved
	_, err := r.do(ctx, http.MethodPost, lib(id, "/remove"), nil, rm, &out)
	return out.Removed, err
}

func (r *Remote) Move(ctx context.Context, id uuid.UUID, moves []apitypes.ScannerMove) error {
	_, err := r.do(ctx, http.MethodPost, lib(id, "/moves"), nil, apitypes.ScannerMoves{Moves: moves}, nil)
	return err
}

func (r *Remote) WriteImages(ctx context.Context, id uuid.UUID, in apitypes.ScannerImages) error {
	_, err := r.do(ctx, http.MethodPost, lib(id, "/images"), nil, in, nil)
	return err
}

func (r *Remote) WriteNfo(ctx context.Context, id uuid.UUID, docs []apitypes.ScannerNfoDocument) error {
	_, err := r.do(ctx, http.MethodPost, lib(id, "/nfo"), nil, apitypes.ScannerNfoWrite{Documents: docs}, nil)
	return err
}

func (r *Remote) SetNames(ctx context.Context, id uuid.UUID, names []apitypes.ScannerName) error {
	_, err := r.do(ctx, http.MethodPost, lib(id, "/names"), nil, apitypes.ScannerNames{Names: names}, nil)
	return err
}

func (r *Remote) Refresh(ctx context.Context, id uuid.UUID, in apitypes.ScannerRefresh) error {
	_, err := r.do(ctx, http.MethodPost, lib(id, "/refresh"), nil, in, nil)
	return err
}

func (r *Remote) PutCover(ctx context.Context, item uuid.UUID, ext string, image io.Reader) error {
	q := url.Values{"ext": {ext}}
	_, err := r.send(ctx, http.MethodPut, "/scanner/items/"+item.String()+"/cover", q, "application/octet-stream", image, nil)
	return err
}
