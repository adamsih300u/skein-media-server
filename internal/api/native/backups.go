package native

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/backup"
)

// restartDelay lets the 202 reach the admin before the process ends.
const restartDelay = time.Second

func (s *Server) backupsReady(ctx context.Context) bool { return isAdmin(ctx) && s.Backups != nil }

func adminName(ctx context.Context) string {
	p, _ := auth.FromContext(ctx)
	return p.UserName
}

func (s *Server) backupInfo(in backup.Info) apitypes.Backup {
	return apitypes.Backup{
		Name: in.Name, Kind: apitypes.BackupKind(in.Kind), CreatedAt: in.CreatedAt, SizeBytes: in.Size,
		Migration: in.Migration, ServerVersion: in.ServerVersion, Restorable: s.Backups.Restorable(in),
	}
}

func (s *Server) backupList(ctx context.Context) (apitypes.BackupList, error) {
	list, err := s.Backups.Store.List()
	if err != nil {
		return apitypes.BackupList{}, err
	}
	keep, err := s.Backups.Setting.Keep(ctx)
	if err != nil {
		return apitypes.BackupList{}, err
	}
	free, _ := s.Backups.Store.Free()
	warning, notice := s.Backups.Health(ctx)
	out := apitypes.BackupList{
		BackupDir: s.Backups.Store.Dir(), Keep: keep, FreeBytes: int64(min(free, 1<<62)),
		LastRestoreError: s.Backups.Store.LastFailure(), Warning: warning, Notice: notice, Backups: []apitypes.Backup{},
		Running: s.Backups.Running(),
	}
	for _, in := range list {
		out.Backups = append(out.Backups, s.backupInfo(in))
	}
	return out, nil
}

// GetBackups lists the kept archives (admin).
func (s *Server) GetBackups(ctx context.Context, _ apitypes.GetBackupsRequestObject) (apitypes.GetBackupsResponseObject, error) {
	if !s.backupsReady(ctx) {
		return apitypes.GetBackups403JSONResponse(errBody(adminOnly)), nil
	}
	out, err := s.backupList(ctx)
	if err != nil {
		return nil, err
	}
	return apitypes.GetBackups200JSONResponse(out), nil
}

// CreateBackup makes an archive now (admin).
func (s *Server) CreateBackup(ctx context.Context, _ apitypes.CreateBackupRequestObject) (apitypes.CreateBackupResponseObject, error) {
	if !s.backupsReady(ctx) {
		return apitypes.CreateBackup403JSONResponse(errBody(adminOnly)), nil
	}
	in, err := s.Backups.Create(context.WithoutCancel(ctx), backup.Manual)
	if errors.Is(err, backup.ErrBusy) {
		return apitypes.CreateBackup409JSONResponse(errBody("A backup is running. Wait for it to finish.")), nil
	}
	if err != nil {
		return nil, err
	}
	slog.Info("backup made", "name", in.Name, "by", adminName(ctx))
	return apitypes.CreateBackup201JSONResponse(s.backupInfo(in)), nil
}

// SaveBackupSettings sets how many archives the server keeps (admin).
func (s *Server) SaveBackupSettings(ctx context.Context, req apitypes.SaveBackupSettingsRequestObject) (apitypes.SaveBackupSettingsResponseObject, error) {
	if !s.backupsReady(ctx) {
		return apitypes.SaveBackupSettings403JSONResponse(errBody(adminOnly)), nil
	}
	err := s.Backups.SetKeep(ctx, req.Body.Keep)
	if errors.Is(err, backup.ErrKeep) {
		msg := fmt.Sprintf("Keep a number from %d to %d.", backup.MinKeep, backup.MaxKeep)
		return apitypes.SaveBackupSettings400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(msg))}, nil
	}
	if err != nil {
		return nil, err
	}
	out, err := s.backupList(ctx)
	if err != nil {
		return nil, err
	}
	return apitypes.SaveBackupSettings200JSONResponse(out), nil
}

// UploadBackup adds an archive made elsewhere (admin).
func (s *Server) UploadBackup(ctx context.Context, req apitypes.UploadBackupRequestObject) (apitypes.UploadBackupResponseObject, error) {
	if !s.backupsReady(ctx) {
		return apitypes.UploadBackup403JSONResponse(errBody(adminOnly)), nil
	}
	in, err := s.Backups.Upload(req.Params.Name, req.Body)
	switch {
	case errors.Is(err, backup.ErrExists):
		return apitypes.UploadBackup409JSONResponse(errBody("A backup with that name exists. Rename the file or delete the old one.")), nil
	case errors.Is(err, backup.ErrCorrupt), errors.Is(err, backup.ErrBadName):
		return uploadRefused("The file is not a whole Skein backup. Upload the archive again."), nil
	case errors.Is(err, backup.ErrTooNew):
		return uploadRefused("The backup comes from a newer server. Update this server first."), nil
	case err != nil:
		return nil, err
	}
	slog.Info("backup uploaded", "name", in.Name, "by", adminName(ctx))
	return apitypes.UploadBackup201JSONResponse(s.backupInfo(in)), nil
}

func uploadRefused(msg string) apitypes.UploadBackupResponseObject {
	return apitypes.UploadBackup400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(msg))}
}

// DeleteBackup removes an archive (admin).
func (s *Server) DeleteBackup(ctx context.Context, req apitypes.DeleteBackupRequestObject) (apitypes.DeleteBackupResponseObject, error) {
	if !s.backupsReady(ctx) {
		return apitypes.DeleteBackup403JSONResponse(errBody(adminOnly)), nil
	}
	err := s.Backups.Store.Delete(req.Name)
	if errors.Is(err, backup.ErrNotFound) || errors.Is(err, backup.ErrBadName) {
		return apitypes.DeleteBackup404JSONResponse(errBody("No such backup.")), nil
	}
	if err != nil {
		return nil, err
	}
	slog.Info("backup deleted", "name", req.Name, "by", adminName(ctx))
	return apitypes.DeleteBackup204Response{}, nil
}

// DownloadBackup streams an archive (admin).
func (s *Server) DownloadBackup(ctx context.Context, req apitypes.DownloadBackupRequestObject) (apitypes.DownloadBackupResponseObject, error) {
	if !s.backupsReady(ctx) {
		return apitypes.DownloadBackup403JSONResponse(errBody(adminOnly)), nil
	}
	path, err := s.Backups.Store.Path(req.Name)
	if err != nil {
		return apitypes.DownloadBackup404JSONResponse(errBody("No such backup.")), nil
	}
	f, err := os.Open(path)
	if err != nil {
		return apitypes.DownloadBackup404JSONResponse(errBody("No such backup.")), nil
	}
	st, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	slog.Info("backup downloaded", "name", req.Name, "by", adminName(ctx))
	return archiveResponse{apitypes.DownloadBackup200ApplicationoctetStreamResponse{Body: f, ContentLength: st.Size()}, req.Name}, nil
}

// archiveResponse names the file for the browser's save dialog.
type archiveResponse struct {
	apitypes.DownloadBackup200ApplicationoctetStreamResponse
	name string
}

func (r archiveResponse) VisitDownloadBackupResponse(w http.ResponseWriter) error {
	w.Header().Set("Content-Disposition", `attachment; filename="`+r.name+`"`)
	return r.DownloadBackup200ApplicationoctetStreamResponse.VisitDownloadBackupResponse(w)
}

// RestoreBackup stages a restore and restarts the server (admin).
func (s *Server) RestoreBackup(ctx context.Context, req apitypes.RestoreBackupRequestObject) (apitypes.RestoreBackupResponseObject, error) {
	if !s.backupsReady(ctx) {
		return apitypes.RestoreBackup403JSONResponse(errBody(adminOnly)), nil
	}
	if req.Body == nil || req.Body.Confirm != req.Name {
		msg := "Type the archive name to confirm."
		return apitypes.RestoreBackup400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(msg))}, nil
	}
	err := s.Backups.Stage(context.WithoutCancel(ctx), req.Name, adminName(ctx))
	switch {
	case errors.Is(err, backup.ErrNotFound), errors.Is(err, backup.ErrBadName):
		return apitypes.RestoreBackup404JSONResponse(errBody("No such backup.")), nil
	case errors.Is(err, backup.ErrTooNew):
		return apitypes.RestoreBackup409JSONResponse(errBody("The backup comes from a newer server. Update this server first.")), nil
	case errors.Is(err, backup.ErrBusy):
		return apitypes.RestoreBackup409JSONResponse(errBody("A backup is running. Wait for it to finish.")), nil
	case err != nil:
		return nil, err
	}
	slog.Warn("restore staged, restarting", "name", req.Name, "by", adminName(ctx))
	if s.Restart != nil {
		time.AfterFunc(restartDelay, s.Restart)
	}
	return apitypes.RestoreBackup202JSONResponse{Name: req.Name}, nil
}
