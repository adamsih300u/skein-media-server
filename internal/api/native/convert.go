package native

import (
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/media"
)

func itemBody(it catalog.Item, tags map[media.ImageKind]string, ud catalog.UserData) apitypes.Item {
	b := apitypes.Item{
		Id: it.ID, LibraryId: it.LibraryID, ParentId: it.ParentID, SeriesId: it.SeriesID,
		Kind: apitypes.ItemKind(it.Kind), Name: it.Name, Year: intp(it.Year),
		IndexNumber: intp(it.IndexNumber), ParentIndexNumber: intp(it.ParentIndexNumber),
		DurationMs: it.DurationMs, Width: intp(it.Width), Height: intp(it.Height), DateAdded: it.DateAdded, AirDate: dateOut(it.AirDate),
	}
	u := userDataBody(ud)
	b.UserData = &u
	if len(tags) > 0 {
		t := make(apitypes.ImageTags, len(tags))
		for k, v := range tags {
			t[string(k)] = v
		}
		b.ImageTags = &t
	}
	return b
}

func detailBody(it catalog.Item, tags map[media.ImageKind]string, ud catalog.UserData, meta media.Metadata, admin bool) apitypes.ItemDetail {
	b := itemBody(it, tags, ud)
	d := apitypes.ItemDetail{
		Id: b.Id, LibraryId: b.LibraryId, ParentId: b.ParentId, SeriesId: b.SeriesId, Kind: b.Kind,
		Name: b.Name, Year: b.Year, IndexNumber: b.IndexNumber, ParentIndexNumber: b.ParentIndexNumber,
		DurationMs: b.DurationMs, Width: b.Width, Height: b.Height, DateAdded: b.DateAdded, AirDate: b.AirDate, ImageTags: b.ImageTags, UserData: b.UserData,
		Container: it.Container, SizeBytes: it.SizeBytes, Streams: streamsBody(it.Streams),
		Metadata: metadataBody(meta),
	}
	if admin {
		d.Path = it.Path
	}
	return d
}

func streamsBody(in media.Streams) []apitypes.MediaStream {
	out := make([]apitypes.MediaStream, len(in))
	for i, s := range in {
		out[i] = apitypes.MediaStream{
			Index: s.Index, Type: apitypes.MediaStreamType(s.Type), Codec: s.Codec,
			Profile: strp(s.Profile), Language: strp(s.Language), Title: strp(s.Title),
			Default: boolp(s.Default), Forced: boolp(s.Forced),
			Width: nonzero(s.Width), Height: nonzero(s.Height), Channels: nonzero(s.Channels),
			BitDepth: nonzero(s.BitDepth),
		}
		if s.FrameRate > 0 {
			fr := float32(s.FrameRate)
			out[i].FrameRate = &fr
		}
		if s.BitRate > 0 {
			br := s.BitRate
			out[i].BitRate = &br
		}
	}
	return out
}

func intp(v *int32) *int {
	if v == nil {
		return nil
	}
	n := int(*v)
	return &n
}

func nonzero(v int) *int {
	if v == 0 {
		return nil
	}
	return &v
}

func strp(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func boolp(b bool) *bool {
	if !b {
		return nil
	}
	return &b
}

// dateOut is the API form of an air date.
func dateOut(t *time.Time) *openapi_types.Date {
	if t == nil {
		return nil
	}
	return &openapi_types.Date{Time: *t}
}
