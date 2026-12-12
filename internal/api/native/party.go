package native

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/party"
)

const (
	msgNoParty = "room not found"
	// partyBeat is how often a member is sent the room again, so a client
	// that drifted or missed an update can catch up.
	partyBeat = 10 * time.Second
)

func partyState(s party.Snapshot) apitypes.PartyState {
	return apitypes.PartyState{
		Id: s.ID, ItemId: s.ItemID, Playing: s.Playing, PositionMs: s.PositionMs,
		Members: append([]string{}, s.Members...), Rev: s.Rev,
	}
}

// partyItem is the name of a room's item, or ErrNotFound when the room is
// unknown or its item is hidden from the caller. Both look the same.
func (s *Server) partyItem(ctx context.Context, id string) (apitypes.PartyInfo, error) {
	room, err := s.Parties.Current(ctx, id)
	if errors.Is(err, party.ErrNotFound) {
		return apitypes.PartyInfo{}, catalog.ErrNotFound
	}
	if err != nil {
		return apitypes.PartyInfo{}, err
	}
	it, err := s.Catalog.Item(ctx, room.ItemID)
	if err != nil {
		return apitypes.PartyInfo{}, err
	}
	return apitypes.PartyInfo{Id: id, ItemId: it.ID, ItemName: it.Name}, nil
}

// CreateParty opens a room for an item the caller can play.
func (s *Server) CreateParty(ctx context.Context, req apitypes.CreatePartyRequestObject) (apitypes.CreatePartyResponseObject, error) {
	if s.Parties == nil {
		return apitypes.CreateParty503JSONResponse(errBody("watch together is not available")), nil
	}
	f, err := s.Catalog.File(ctx, req.Body.ItemId)
	if errors.Is(err, catalog.ErrNotFound) {
		return apitypes.CreateParty404JSONResponse(errBody("nothing to play")), nil
	}
	if err != nil {
		return nil, err
	}
	it, err := s.Catalog.Item(ctx, f.ID)
	if err != nil {
		return nil, err
	}
	id, err := s.Parties.Create(ctx, f.ID)
	if errors.Is(err, party.ErrBusy) {
		return apitypes.CreateParty503JSONResponse(errBody(err.Error())), nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.CreateParty201JSONResponse(apitypes.PartyInfo{Id: id, ItemId: f.ID, ItemName: it.Name}), nil
}

// GetParty describes a room to someone who may watch its item.
func (s *Server) GetParty(ctx context.Context, req apitypes.GetPartyRequestObject) (apitypes.GetPartyResponseObject, error) {
	if s.Parties == nil {
		return apitypes.GetParty404JSONResponse(errBody(msgNoParty)), nil
	}
	info, err := s.partyItem(ctx, req.Id)
	if errors.Is(err, catalog.ErrNotFound) {
		return apitypes.GetParty404JSONResponse(errBody(msgNoParty)), nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.GetParty200JSONResponse(info), nil
}

// SendPartyCommand plays, pauses or seeks the room. Only members may.
func (s *Server) SendPartyCommand(ctx context.Context, req apitypes.SendPartyCommandRequestObject) (apitypes.SendPartyCommandResponseObject, error) {
	p, _ := auth.FromContext(ctx)
	if s.Parties == nil {
		return apitypes.SendPartyCommand404JSONResponse(errBody(msgNoParty)), nil
	}
	err := s.Parties.Do(ctx, req.Id, p.UserID, party.Command{Action: party.Action(req.Body.Action), PositionMs: req.Body.PositionMs})
	switch {
	case errors.Is(err, party.ErrNotFound):
		return apitypes.SendPartyCommand404JSONResponse(errBody(msgNoParty)), nil
	case errors.Is(err, party.ErrInvalid):
		return apitypes.SendPartyCommand400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	case err != nil:
		return nil, err
	}
	return apitypes.SendPartyCommand204Response{}, nil
}

// StreamParty joins the caller to a room and follows it until they leave.
func (s *Server) StreamParty(ctx context.Context, req apitypes.StreamPartyRequestObject) (apitypes.StreamPartyResponseObject, error) {
	if s.Parties == nil {
		return apitypes.StreamParty404JSONResponse(errBody(msgNoParty)), nil
	}
	if _, err := s.partyItem(ctx, req.Id); errors.Is(err, catalog.ErrNotFound) {
		return apitypes.StreamParty404JSONResponse(errBody(msgNoParty)), nil
	} else if err != nil {
		return nil, err
	}
	p, _ := auth.FromContext(ctx)
	sub, err := s.Parties.Join(ctx, req.Id, p.UserID, p.UserName)
	switch {
	case errors.Is(err, party.ErrNotFound):
		return apitypes.StreamParty404JSONResponse(errBody(msgNoParty)), nil
	case errors.Is(err, party.ErrFull):
		return apitypes.StreamParty409JSONResponse(errBody(err.Error())), nil
	case err != nil:
		return nil, err
	}
	return partyStream{r: requestFrom(ctx), sub: sub}, nil
}

// partyStream writes the room's states as server-sent events.
type partyStream struct {
	r   *http.Request
	sub *party.Sub
}

func (v partyStream) VisitStreamPartyResponse(w http.ResponseWriter) error {
	defer v.sub.Leave()
	rc := http.NewResponseController(w)
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-cache")
	h.Set("X-Accel-Buffering", "no") // a proxy must not hold events back
	w.WriteHeader(http.StatusOK)
	send := func(s party.Snapshot) bool {
		b, err := json.Marshal(partyState(s))
		if err != nil {
			return false
		}
		_, err = fmt.Fprintf(w, "event: state\ndata: %s\n\n", b)
		return err == nil && rc.Flush() == nil
	}
	beat := time.NewTicker(partyBeat)
	defer beat.Stop()
	for {
		select {
		case <-v.r.Context().Done():
			return nil
		case s := <-v.sub.C:
			if !send(s) {
				return nil
			}
		case <-beat.C:
			s, err := v.sub.Beat(v.r.Context())
			if err != nil || !send(s) {
				return nil
			}
		}
	}
}

// PollParty joins the caller to a room and returns its state. A client that
// cannot stream calls it every few seconds (ADR 0065).
func (s *Server) PollParty(ctx context.Context, req apitypes.PollPartyRequestObject) (apitypes.PollPartyResponseObject, error) {
	if s.Parties == nil {
		return apitypes.PollParty404JSONResponse(errBody(msgNoParty)), nil
	}
	if _, err := s.partyItem(ctx, req.Id); errors.Is(err, catalog.ErrNotFound) {
		return apitypes.PollParty404JSONResponse(errBody(msgNoParty)), nil
	} else if err != nil {
		return nil, err
	}
	p, _ := auth.FromContext(ctx)
	snap, err := s.Parties.Poll(ctx, req.Id, p.UserID, p.UserName)
	switch {
	case errors.Is(err, party.ErrNotFound):
		return apitypes.PollParty404JSONResponse(errBody(msgNoParty)), nil
	case errors.Is(err, party.ErrFull):
		return apitypes.PollParty409JSONResponse(errBody(err.Error())), nil
	case err != nil:
		return nil, err
	}
	return apitypes.PollParty200JSONResponse(partyState(snap)), nil
}

// LeaveParty ends the caller's stay in a room they joined by polling.
func (s *Server) LeaveParty(ctx context.Context, req apitypes.LeavePartyRequestObject) (apitypes.LeavePartyResponseObject, error) {
	if s.Parties == nil {
		return apitypes.LeaveParty204Response{}, nil
	}
	p, _ := auth.FromContext(ctx)
	if err := s.Parties.Quit(ctx, req.Id, p.UserID); err != nil {
		return nil, err
	}
	return apitypes.LeaveParty204Response{}, nil
}

// InviteToParty sends a room to another user as a recommendation of its item.
func (s *Server) InviteToParty(ctx context.Context, req apitypes.InviteToPartyRequestObject) (apitypes.InviteToPartyResponseObject, error) {
	if s.Parties == nil {
		return apitypes.InviteToParty404JSONResponse(errBody(msgNoParty)), nil
	}
	info, err := s.partyItem(ctx, req.Id)
	if errors.Is(err, catalog.ErrNotFound) {
		return apitypes.InviteToParty404JSONResponse(errBody(msgNoParty)), nil
	}
	if err != nil {
		return nil, err
	}
	note := ""
	if req.Body.Note != nil {
		note = *req.Body.Note
	}
	err = s.Catalog.Invite(ctx, info.ItemId, req.Body.ToUser, note, req.Id)
	switch {
	case errors.Is(err, catalog.ErrNotFound):
		return apitypes.InviteToParty404JSONResponse(errBody("room or recipient not found")), nil
	case errors.Is(err, catalog.ErrNoteTooLong):
		return apitypes.InviteToParty400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	case errors.Is(err, catalog.ErrRateLimited):
		return apitypes.InviteToParty429JSONResponse(errBody(err.Error())), nil
	case err != nil:
		return nil, err
	}
	return apitypes.InviteToParty204Response{}, nil
}
