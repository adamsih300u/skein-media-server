package native

import (
	"context"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/hwenc"
)

// GetTranscodeReport lists this server's video encoders and whether the
// hardware ones work (admin).
func (s *Server) GetTranscodeReport(ctx context.Context, _ apitypes.GetTranscodeReportRequestObject) (apitypes.GetTranscodeReportResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.GetTranscodeReport403JSONResponse(errBody(adminOnly)), nil
	}
	if s.Encoders == nil {
		return apitypes.GetTranscodeReport404JSONResponse(errBody("this server has no transcode role")), nil
	}
	rep, err := s.Encoders.Get(ctx)
	if err != nil {
		return nil, err
	}
	return apitypes.GetTranscodeReport200JSONResponse(reportBody(rep)), nil
}

func reportBody(r hwenc.Report) apitypes.TranscodeReport {
	out := apitypes.TranscodeReport{
		Version: r.Version, Pins: r.Pins,
		Codecs:  make([]apitypes.CodecEncoders, len(r.Codecs)),
		Devices: make([]apitypes.EncoderDevice, len(r.Devices)),
	}
	for i, c := range r.Codecs {
		encs := make([]apitypes.EncoderStatus, len(c.Encoders))
		for j, e := range c.Encoders {
			encs[j] = apitypes.EncoderStatus{
				Name: e.Name, Family: string(e.Family), Hardware: e.Hardware(),
				Status: apitypes.EncoderStatusStatus(e.Status),
			}
			if e.Detail != "" {
				d := e.Detail
				encs[j].Detail = &d
			}
		}
		out.Codecs[i] = apitypes.CodecEncoders{Codec: c.Codec, Encoders: encs}
	}
	for i, d := range r.Devices {
		out.Devices[i] = apitypes.EncoderDevice{Path: d.Path, Present: d.Present}
	}
	return out
}
