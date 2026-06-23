package auth

import (
	"bytes"
	"context"
	"errors"
	"fibo/internal/common"
	"fibo/internal/common/provider"
	"fibo/internal/feature/activitylog"
	"fibo/internal/repository"
	"fibo/pkg/logger"
	"fibo/pkg/utils"
	"fibo/pkg/validator"
	"fmt"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"image"
	"image/jpeg"
)

type Service struct {
	repo            repository.Querier
	log             logger.ILogger
	validate        validator.Validator
	token           utils.Manager
	storageProvider provider.IStorageProvider
	activityLogger  activitylog.IActivityService
}

func NewAuthService(
	repo repository.Querier,
	log logger.ILogger,
	validate validator.Validator,
	token utils.Manager,
	storageProvider provider.IStorageProvider,
	activityLogger activitylog.IActivityService,
) IAuthService {
	return &Service{
		repo:            repo,
		log:             log,
		validate:        validate,
		token:           token,
		storageProvider: storageProvider,
		activityLogger:  activityLogger,
	}
}

type IAuthService interface {
	Login(ctx context.Context, req LoginRequest) (*LoginResponse, error)
	Register(ctx context.Context, req RegisterRequest) (*ProfileResponse, error)
	Profile(ctx context.Context, userID uuid.UUID) (*ProfileResponse, error)
	UploadAvatar(ctx context.Context, userID uuid.UUID, data []byte) (*ProfileResponse, error)
	UpdatePassword(ctx context.Context, userID uuid.UUID, req UpdatePasswordRequest) error
	RefreshToken(ctx context.Context, refreshToken string) (*LoginResponse, error)
}

func (s *Service) Profile(ctx context.Context, userID uuid.UUID) (*ProfileResponse, error) {
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, common.ErrNotFound
	}

	if user.Avatar != nil {
		avatarURL, err := s.storageProvider.AvatarLink(ctx, user.ID, *user.Avatar)
		if err != nil {
			switch {
			case errors.Is(err, common.ErrAvatarNotFound):
				s.log.Errorf("[Profile] Avatar not found for user: %v", userID)
				avatarURL = ""
			case errors.Is(err, common.ErrAvatarLink):
				s.log.Errorf("[Profile] Failed to generate avatar link for user: %v", userID)
				return nil, common.ErrAvatarLink
			default:
				s.log.Errorf("[Profile] Unexpected error while generating avatar link for user: %v: %v", userID, err)
			}
		}
		user.Avatar = &avatarURL
	} else {
		user.Avatar = nil
	}

	response := ProfileResponse{
		ID:        user.ID,
		IsActive:  user.IsActive,
		Username:  user.Username,
		Email:     user.Email,
		CreatedAt: user.CreatedAt.Time,
		UpdatedAt: user.UpdatedAt.Time,
		Avatar:    user.Avatar,
		Role:      user.Role,
	}

	return &response, nil

}

func (s *Service) UpdatePassword(ctx context.Context, userID uuid.UUID, req UpdatePasswordRequest) error {
	err := s.validate.Validate(req)
	if err != nil {
		return err
	}

	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		s.log.Errorf("[UpdatePassword] Failed to find user by ID: %v", userID)
		return common.ErrNotFound
	}

	if !utils.CheckPassword(user.Password, req.OldPassword) {
		s.log.Errorf("[UpdatePassword] Incorrect old password for user: %v", userID)
		return common.ErrInvalidCredentials
	}

	bcrypt, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		s.log.Errorf("[UpdatePassword] Failed to hash new password: %v", err)
		return common.ErrInvalidCredentials
	}

	params := repository.UpdateUserPasswordParams{
		ID:       userID,
		Password: bcrypt,
	}

	if err := s.repo.UpdateUserPassword(ctx, params); err != nil {
		s.log.Errorf("[UpdatePassword] Failed to update user password: %v", err)
		return common.ErrInternal
	}

	actorID, ok := ctx.Value(common.UserIDKey).(uuid.UUID)
	if !ok {
		s.log.Warnf("[UpdatePassword] Actor user ID not found in context for activity logging")
	}

	logDetails := map[string]interface{}{
		"updated_username": user.Username,
		"updated_email":    user.Email,
		"updated_role":     user.Role,
	}

	s.activityLogger.Log(
		ctx,
		actorID,
		repository.LogActionTypeUPDATEPASSWORD,
		repository.LogEntityTypeUSER,
		user.ID.String(),
		logDetails,
	)

	return nil
}

func (s *Service) UploadAvatar(ctx context.Context, userID uuid.UUID, data []byte) (*ProfileResponse, error) {
	const maxSize = 3 * 1024 * 1024
	if len(data) > maxSize {
		s.log.Errorf("[UploadAvatar] File size exceeds limit: %d bytes", len(data))
		return nil, common.ErrFileTooLarge
	}

	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		s.log.Errorf("[UploadAvatar] Failed to decode image: %v", err)
		return nil, common.ErrFileTypeNotSupported
	}
	bounds := img.Bounds()
	if bounds.Dx() != bounds.Dy() {
		s.log.Errorf("[UploadAvatar] Image is not square: %dx%d", bounds.Dx(), bounds.Dy())
		return nil, common.ErrImageNotSquare
	}

	var buf bytes.Buffer
	err = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 75})
	if err != nil {
		s.log.Errorf("[UploadAvatar] Failed to encode image: %v", err)
		return nil, common.ErrImageProcessingFailed
	}

	filename := "avatars/" + userID.String() + ".jpg"

	url, err := s.storageProvider.UploadAvatar(ctx, filename, buf.Bytes())
	if err != nil {
		s.log.Errorf("[UploadAvatar] Failed to upload avatar: %v", err)
		return nil, common.ErrUploadFailed
	}

	params := repository.UpdateUserParams{
		ID:     userID,
		Avatar: &filename,
	}
	profile, err := s.repo.UpdateUser(ctx, params)
	if err != nil {
		s.log.Errorf("[UploadAvatar] Failed to update user avatar: %v", err)
		return nil, common.ErrUploadFailed
	}

	s.log.Infof("[UploadAvatar] profile updated successfully: %v", profile.Username)

	actorID, ok := ctx.Value(common.UserIDKey).(uuid.UUID)
	if !ok {
		s.log.Warnf("[UploadAvatar] Actor user ID not found in context for activity logging")
	}
	logDetails := map[string]interface{}{
		"updated_username": profile.Username,
		"updated_email":    profile.Email,
		"updated_role":     profile.Role,
		"updated_avatar":   url,
	}
	s.activityLogger.Log(
		ctx,
		actorID,
		repository.LogActionTypeUPDATEAVATAR,
		repository.LogEntityTypeUSER,
		profile.ID.String(),
		logDetails,
	)

	return &ProfileResponse{
		ID:        profile.ID,
		IsActive:  profile.IsActive,
		Username:  profile.Username,
		Email:     profile.Email,
		Avatar:    &url,
		CreatedAt: profile.CreatedAt.Time,
		UpdatedAt: profile.UpdatedAt.Time,
		Role:      profile.Role,
	}, nil
}

func (s *Service) Register(ctx context.Context, req RegisterRequest) (*ProfileResponse, error) {
	err := s.validate.Validate(req)
	if err != nil {
		return nil, err
	}

	if _, err := s.repo.GetUserByEmail(ctx, req.Email); err == nil {
		return nil, common.ErrEmailExists
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("failed check email existence: %w", err)
	}

	if _, err := s.repo.GetUserByUsername(ctx, req.Username); err == nil {
		return nil, common.ErrUsernameExists
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("failed check username existence: %w", err)
	}

	userUUID, err := uuid.NewV7()
	if err != nil {
		s.log.Errorf("[Register] Failed to create user UUID: %v", err)
		return nil, err
	}

	bcrypt, err := utils.HashPassword(req.Password)
	if err != nil {
		s.log.Errorf("[Register] Failed to hash password: %v", err)
		return nil, common.ErrInvalidInput
	}

	params := repository.CreateUserParams{
		ID:       userUUID,
		Username: req.Username,
		Email:    req.Email,
		Password: bcrypt,
		Avatar:   nil,
		Role:     req.Role,
	}

	user, err := s.repo.CreateUser(ctx, params)
	if err != nil {
		s.log.Errorf("[Register] Failed to create user: %v", err)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			return nil, common.ErrNotFound
		case errors.Is(err, common.ErrUserExists):
			return nil, common.ErrUserExists
		default:
			return nil, common.ErrInternal
		}
	}

	actorID, ok := ctx.Value(common.UserIDKey).(uuid.UUID)
	if !ok {
		s.log.Warnf("[Register] Actor user ID not found in context for activity logging")
	}

	logDetails := map[string]interface{}{
		"created_username": user.Username,
		"created_email":    user.Email,
		"created_role":     user.Role,
	}

	s.activityLogger.Log(
		ctx,
		actorID,
		repository.LogActionTypeCREATE,
		repository.LogEntityTypeUSER,
		user.ID.String(),
		logDetails,
	)

	return &ProfileResponse{
		ID:        user.ID,
		IsActive:  user.IsActive,
		Username:  user.Username,
		Email:     user.Email,
		CreatedAt: user.CreatedAt.Time,
		UpdatedAt: user.UpdatedAt.Time,
		Avatar:    user.Avatar,
		Role:      user.Role,
	}, nil
}

func (s *Service) Login(ctx context.Context, req LoginRequest) (*LoginResponse, error) {
	err := s.validate.Validate(req)
	if err != nil {
		return nil, err
	}

	user, err := s.repo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			s.log.Errorf("[Login] Failed to find user by email 1: %v", req.Email)
			return nil, common.ErrNotFound
		default:
			s.log.Errorf("[Login] Failed to find user by email 2: %v", req.Email)
			return nil, common.ErrInvalidCredentials
		}
	}

	logDetails := map[string]interface{}{
		"login_username": user.Username,
		"login_email":    user.Email,
		"login_role":     user.Role,
	}

	password := utils.CheckPassword(user.Password, req.Password)
	if !password {
		s.log.Errorf("[Login] Failed to find user by email: %v", req.Email)
		s.activityLogger.Log(
			ctx,
			user.ID,
			repository.LogActionTypeLOGINFAILED,
			repository.LogEntityTypeUSER,
			user.ID.String(),
			logDetails,
		)
		return nil, common.ErrInvalidCredentials
	}

	token, expiredAt, err := s.token.GenerateToken(user.Username, user.Email, user.ID, string(user.Role))
	if err != nil {
		s.log.Errorf("[Login] Failed to generate Token: %v", err)
		s.activityLogger.Log(
			ctx,
			user.ID,
			repository.LogActionTypeLOGINFAILED,
			repository.LogEntityTypeUSER,
			user.ID.String(),
			logDetails,
		)
		return nil, common.ErrInvalidCredentials
	}

	refreshToken, _, err := s.token.GenerateRefreshToken(user.Username, user.Email, user.ID, string(user.Role))
	if err != nil {
		s.log.Errorf("[Login] Failed to generate Refresh Token: %v", err)
		return nil, common.ErrInternal
	}

	if err := s.repo.UpdateRefreshToken(ctx, repository.UpdateRefreshTokenParams{
		ID:           user.ID,
		RefreshToken: &refreshToken,
	}); err != nil {
		s.log.Errorf("[Login] Failed to update refresh token: %v", err)
		return nil, common.ErrInternal
	}

	s.activityLogger.Log(
		ctx,
		user.ID,
		repository.LogActionTypeLOGINSUCCESS,
		repository.LogEntityTypeUSER,
		user.ID.String(),
		logDetails,
	)

	return &LoginResponse{
		ExpiredAt:    expiredAt,
		Token:        token,
		RefreshToken: refreshToken,
		Profile: ProfileResponse{
			ID:        user.ID,
			IsActive:  user.IsActive,
			Username:  user.Username,
			Email:     user.Email,
			CreatedAt: user.CreatedAt.Time,
			UpdatedAt: user.UpdatedAt.Time,
			Role:      user.Role,
		},
	}, nil
}

func (s *Service) RefreshToken(ctx context.Context, refreshToken string) (*LoginResponse, error) {
	claims, err := s.token.VerifyToken(refreshToken)
	if err != nil {
		s.log.Errorf("[RefreshToken] Invalid token: %v", err)
		return nil, common.ErrUnauthorized
	}

	if claims.Type != "refresh" {
		s.log.Errorf("[RefreshToken] Invalid token type: %v", claims.Type)
		return nil, common.ErrUnauthorized
	}

	user, err := s.repo.GetUserByID(ctx, claims.UserID)
	if err != nil {
		s.log.Errorf("[RefreshToken] User not found: %v", claims.UserID)
		return nil, common.ErrUnauthorized
	}

	if user.RefreshToken == nil || *user.RefreshToken != refreshToken {
		s.log.Errorf("[RefreshToken] Token mismatch or revoked for user: %v", claims.UserID)
		return nil, common.ErrUnauthorized
	}

	newAccessToken, newExpiredAt, err := s.token.GenerateToken(user.Username, user.Email, user.ID, string(user.Role))
	if err != nil {
		s.log.Errorf("[RefreshToken] Failed to generate access token: %v", err)
		return nil, common.ErrInternal
	}

	newRefreshToken, _, err := s.token.GenerateRefreshToken(user.Username, user.Email, user.ID, string(user.Role))
	if err != nil {
		s.log.Errorf("[RefreshToken] Failed to generate refresh token: %v", err)
		return nil, common.ErrInternal
	}

	if err := s.repo.UpdateRefreshToken(ctx, repository.UpdateRefreshTokenParams{
		ID:           user.ID,
		RefreshToken: &newRefreshToken,
	}); err != nil {
		s.log.Errorf("[RefreshToken] Failed to update refresh token in DB: %v", err)
		return nil, common.ErrInternal
	}

	return &LoginResponse{
		ExpiredAt:    newExpiredAt,
		Token:        newAccessToken,
		RefreshToken: newRefreshToken,
		Profile: ProfileResponse{
			ID:        user.ID,
			IsActive:  user.IsActive,
			Username:  user.Username,
			Email:     user.Email,
			CreatedAt: user.CreatedAt.Time,
			UpdatedAt: user.UpdatedAt.Time,
			Role:      user.Role,
		},
	}, nil
}
