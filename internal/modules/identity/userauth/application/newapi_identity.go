package application

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"github.com/dujiao-next/internal/constants"
	externalidentitydomain "github.com/dujiao-next/internal/modules/identity/externalidentity/domain"
	newapiauth "github.com/dujiao-next/internal/modules/identity/newapiauth/application"
	userdomain "github.com/dujiao-next/internal/modules/identity/user/domain"
	settingsapp "github.com/dujiao-next/internal/modules/settings/application"
	"github.com/dujiao-next/internal/telegramidentity"
	"golang.org/x/crypto/bcrypt"
)

type NewAPIIdentity newapiauth.Identity

func (s *Service) StartNewAPI(ctx context.Context, userID uint, password string) (string, string, error) {
	var version uint64
	if userID != 0 {
		user, err := s.verifyNewAPILocalPassword(userID, password)
		if err != nil {
			return "", "", err
		}
		version = user.TokenVersion
	}
	return newapiauth.Start(ctx, s.newAPIAuthConfig(), userID, version)
}

func (s *Service) CompleteNewAPI(ctx context.Context, state, code string) (string, bool, error) {
	return newapiauth.Complete(ctx, s.newAPIAuthConfig(), state, code)
}

func (s *Service) ExchangeNewAPI(ctx context.Context, handle string, userID uint) (*UserLoginResult, error) {
	handoff, err := newapiauth.Exchange(ctx, s.newAPIAuthConfig(), handle, userID)
	if err != nil {
		return nil, err
	}
	if userID != 0 {
		return nil, s.bindNewAPI(ctx, handoff)
	}
	return s.loginNewAPI(ctx, NewAPIIdentity(handoff.Identity), "")
}

func issuerPrefix(issuer string) string {
	hash := sha256.Sum256([]byte(issuer))
	return hex.EncodeToString(hash[:]) + ":"
}

func (p NewAPIIdentity) key() string {
	hash := sha256.Sum256([]byte(p.Subject))
	return issuerPrefix(p.Issuer) + hex.EncodeToString(hash[:])
}

func (p NewAPIIdentity) binding(userID uint) *externalidentitydomain.Identity {
	now := time.Now()
	return &externalidentitydomain.Identity{UserID: userID, Provider: constants.UserOAuthProviderNewAPI, ProviderUserID: p.key(), Username: p.Username, AuthAt: &now, CreatedAt: now, UpdatedAt: now}
}

func (s *Service) loginNewAPI(ctx context.Context, p NewAPIIdentity, invite string) (*UserLoginResult, error) {
	cfg := s.newAPIAuthConfig()
	if !cfg.Valid() || p.Issuer != cfg.Issuer || p.Subject == "" {
		return nil, newapiauth.ErrNewAPIFlow
	}
	const provider = constants.UserOAuthProviderNewAPI
	identity, err := s.userOAuthIdentityRepo.GetByProviderUserID(provider, p.key())
	if err != nil {
		return nil, err
	}
	var user *userdomain.User
	if identity != nil {
		if invite != "" {
			return nil, ErrInviteTicketInvalid
		}
		err = s.authUnitOfWork.WithinTransaction(ctx, func(tx AuthTransaction) error {
			var err error
			user, err = activeTransactionUser(tx, identity.UserID)
			if err != nil {
				return err
			}
			current, err := tx.GetIdentityByProviderUserID(provider, p.key())
			if err != nil {
				return err
			}
			if current == nil || current.ID != identity.ID || current.UserID != user.ID {
				return newapiauth.ErrNewAPIFlow
			}
			now := time.Now()
			current.Username, current.AuthAt, current.UpdatedAt = p.Username, &now, now
			return tx.UpdateIdentity(current)
		})
		if err != nil {
			return nil, err
		}
		return s.completeExternalLogin(user, constants.LoginLogSourceNewAPI)
	}
	policy, err := s.loadRegistrationPolicy(invite)
	if err != nil {
		return nil, err
	}
	if !policy.Enabled {
		return nil, ErrRegistrationDisabled
	}
	if p.Email == "" && policy.EmailDomain.Enabled {
		return nil, settingsapp.ErrEmailDomainNotAllowed
	}
	if p.Email != "" {
		if _, err := normalizeUserSuppliedEmail(p.Email); err != nil {
			return nil, err
		}
		if err := settingsapp.CheckRegistrationEmailDomainAllowed(p.Email, policy.EmailDomain); err != nil {
			return nil, err
		}
	}
	if policy.InviteOnly && invite == "" {
		return s.inviteRequiredResult(inviteTicketClaims{Provider: provider, NewAPI: &p})
	}
	hash, err := generateExternalPlaceholderPassword()
	if err != nil {
		return nil, err
	}
	now := time.Now()
	user = &userdomain.User{Email: p.Email, PasswordHash: hash, PasswordSetupRequired: true, DisplayName: userdomain.SanitizeDisplayName(p.Username), Status: constants.UserStatusActive, CreatedAt: now, UpdatedAt: now}
	if p.Email != "" {
		user.EmailVerifiedAt = &now
	} else {
		// A reserved, non-deliverable address keeps users without verified email separate.
		digest := sha256.Sum256([]byte(p.key()))
		user.Email = telegramidentity.BuildPlaceholderEmail(hex.EncodeToString(digest[:20]))
	}
	err = s.authUnitOfWork.WithinTransaction(ctx, func(tx AuthTransaction) error {
		occupied, err := tx.GetUserByEmail(user.Email)
		if err != nil {
			return err
		}
		if occupied != nil {
			return ErrEmailExists
		}
		if err := createRegisteredUser(tx, user, policy); err != nil {
			return err
		}
		return tx.CreateIdentity(p.binding(user.ID))
	})
	if err != nil {
		return nil, err
	}
	if s.memberLevelSvc != nil {
		_ = s.memberLevelSvc.AssignDefaultLevel(user.ID)
		user, err = s.getActiveUserByID(user.ID)
		if err != nil {
			return nil, err
		}
	}
	return s.completeExternalLogin(user, constants.LoginLogSourceNewAPI)
}

func (s *Service) verifyNewAPILocalPassword(userID uint, password string) (*userdomain.User, error) {
	user, err := s.getActiveUserByID(userID)
	if err != nil {
		return nil, err
	}
	if user.PasswordSetupRequired || user.EmailVerifiedAt == nil || len(password) > 72 || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return nil, ErrInvalidPassword
	}
	return user, nil
}

func (s *Service) bindNewAPI(ctx context.Context, h *newapiauth.Handoff) error {
	p := NewAPIIdentity(h.Identity)
	return s.authUnitOfWork.WithinTransaction(ctx, func(tx AuthTransaction) error {
		user, err := activeTransactionUser(tx, h.UserID)
		if err != nil {
			return err
		}
		if user.TokenVersion != h.TokenVersion || user.PasswordSetupRequired {
			return newapiauth.ErrNewAPIFlow
		}
		current, err := tx.GetIdentityByUserProvider(user.ID, constants.UserOAuthProviderNewAPI)
		if err != nil {
			return err
		}
		if current != nil {
			return ErrUserOAuthAlreadyBound
		}
		occupied, err := tx.GetIdentityByProviderUserID(constants.UserOAuthProviderNewAPI, p.key())
		if err != nil {
			return err
		}
		if occupied != nil {
			return ErrUserOAuthIdentityExists
		}
		return tx.CreateIdentity(p.binding(user.ID))
	})
}

func (s *Service) NewAPIBinding(userID uint) (bool, string, bool, error) {
	user, err := s.getActiveUserByID(userID)
	if err != nil {
		return false, "", false, err
	}
	identity, err := s.userOAuthIdentityRepo.GetByUserProvider(userID, constants.UserOAuthProviderNewAPI)
	if err != nil {
		return false, "", false, err
	}
	canManage := hasUsableLocalPassword(user) && user.EmailVerifiedAt != nil
	if identity == nil {
		return false, "", canManage, nil
	}
	return true, identity.Username, canManage, nil
}

func (s *Service) UnbindNewAPI(userID uint, password string) error {
	if _, err := s.verifyNewAPILocalPassword(userID, password); err != nil {
		return err
	}
	err := s.unbindExternalIdentity(userID, constants.UserOAuthProviderNewAPI)
	if errors.Is(err, errExternalIdentityUnbindLocked) {
		return ErrInvalidPassword
	}
	return err
}
