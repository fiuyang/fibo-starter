package provider

import (
	"context"
	"fibo/internal/common"
	cloudflarer2 "fibo/pkg/cloudflare-r2"
	"fibo/pkg/logger"

	"github.com/google/uuid"
)

type IStorageProvider interface {
	UploadAvatar(ctx context.Context, filename string, data []byte) (string, error)
	AvatarLink(ctx context.Context, userID uuid.UUID, avatar string) (string, error)
}

type StorageProvider struct {
	log logger.ILogger
	r2  cloudflarer2.IR2
}

func NewStorageProvider(log logger.ILogger, r2 cloudflarer2.IR2) IStorageProvider {
	return &StorageProvider{
		log: log,
		r2:  r2,
	}
}

func (r *StorageProvider) UploadAvatar(ctx context.Context, filename string, data []byte) (string, error) {
	if r.r2 == nil {
		r.log.Errorf("UploadAvatar | R2 provider is not initialized")
		return "", common.ErrUploadAvatar
	}

	// Upload to R2
	r2URL, err := r.r2.UploadFile(ctx, filename, data, "image/jpeg")
	if err != nil {
		r.log.Errorf("UploadAvatar | Failed to upload avatar to R2: %v", err)
		return "", common.ErrUploadAvatar
	}

	r.log.Infof("UploadAvatar | Successfully uploaded avatar to R2. URL: %s", r2URL)

	return r2URL, nil
}

func (r *StorageProvider) AvatarLink(ctx context.Context, userID uuid.UUID, avatar string) (string, error) {
	r.log.Infof("AvatarLink | AvatarLink called for user %s with avatar %s", userID.String(), avatar)
	if avatar == "" {
		return "", common.ErrAvatarNotFound
	}
	if r.r2 == nil {
		r.log.Warnf("AvatarLink | R2 provider is not initialized, returning empty string for avatar %s", avatar)
		return "", nil
	}

	// Get link from R2
	r2Url, err := r.r2.GetFileShareLink(ctx, avatar)
	if err != nil {
		r.log.Errorf("AvatarLink | Failed to get avatar link from R2: %v", err)
		return "", common.ErrAvatarLink
	}
	return r2Url, nil
}
