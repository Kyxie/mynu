package service

import (
	"database/sql"
	"errors"
	"time"

	"github.com/kyxie/mynu/auth"
	"github.com/kyxie/mynu/internal/db"
	"github.com/kyxie/mynu/internal/model"
)

const invitationLifetime = 7 * 24 * time.Hour

func (s *Service) PendingRegistrations(u model.User) ([]string, error) {
	if !u.Admin {
		return nil, ErrAdminRequired
	}
	return s.db.PendingRegistrations(time.Now().Unix())
}

func (s *Service) RevokeRegistration(u model.User, address string) error {
	if !u.Admin {
		return ErrAdminRequired
	}
	email := auth.NormalizeEmail(address)
	if email == "" {
		return ErrInvalidEmail
	}
	return s.db.RevokeRegistration(email, time.Now().Unix())
}

func (s *Service) RevokeMenuInvitation(u model.User, menuID, address string) error {
	email := auth.NormalizeEmail(address)
	if email == "" {
		return ErrInvalidEmail
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.OwnedMenuName(menuID, u.ID); err != nil {
		return menuError(err)
	}
	if err := tx.DeleteMenuInvitations(menuID, email); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Service) Invite(u model.User, menuID, address string) error {
	if menuID == "" && !u.Admin {
		return ErrAdminRequired
	}
	email := auth.NormalizeEmail(address)
	if email == "" {
		return ErrInvalidEmail
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	exists, err := auth.AccountExists(tx.Tx, email)
	if err != nil {
		return err
	}
	link := model.Invitation{Email: email, Kind: "site", CanCreate: !exists && u.Admin}
	message := emailContent{
		Subject: "You're invited to Mynu",
		Title:   "Join Mynu",
		Intro:   "You’ve been invited to create a Mynu account.",
		Note:    "This invitation expires in 7 days.",
	}
	if menuID != "" {
		menu, err := tx.MenuAccess(menuID, u.ID)
		if err != nil {
			return menuError(err)
		}
		if !menu.Permissions.InviteMembers {
			return ErrMenuNotFound
		}
		member, err := tx.IsMenuMember(email, menuID)
		if err != nil {
			return err
		}
		if member {
			return ErrAlreadyMember
		}
		if !exists && !u.Admin {
			approved, err := tx.RegistrationAllowed(email, time.Now().Unix())
			if err != nil {
				return err
			}
			if !approved {
				return ErrInvitationRequired
			}
		}
		name := menu.Name
		if name == "" {
			name = "My menu"
		}
		link.Kind, link.MenuID = "menu", &menuID
		message.Subject = "You're invited to a Mynu menu"
		message.Title = "You’re invited to a menu"
		message.Intro = u.Name + " invited you to join “" + name + "” on Mynu."
	} else if exists {
		return ErrAlreadyRegistered
	}
	token, err := issueInvitation(tx, link)
	if err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	message.URL = s.origin + "/#access/" + token
	if link.MenuID == nil {
		message.Action = "Create account"
	} else if exists {
		message.Action = "Join"
	} else {
		message.Action = "Create account and join"
	}
	if err := s.sendEmail(email, message); err != nil {
		s.db.DeleteInvitation(auth.HashToken(token))
		return ErrDeliveryFailed
	}
	return nil
}

func issueInvitation(tx db.Tx, link model.Invitation) (string, error) {
	now := time.Now()
	recent, err := tx.RecentInvitations(link.Kind, link.Email, now.Add(-time.Minute).Unix())
	if err != nil {
		return "", err
	}
	if recent >= 5 {
		return "", ErrMailLimit
	}
	if err := tx.DeleteExpiredInvitations(now.Unix()); err != nil {
		return "", err
	}
	token := auth.NewToken(32)
	err = tx.InsertInvitation(auth.HashToken(token), link, now.Unix(), now.Add(invitationLifetime).Unix())
	return token, err
}

func authorizedInvitation(q db.Queries, current model.User, token string) (model.Invitation, error) {
	if len(token) != 64 {
		return model.Invitation{}, ErrInvalidLink
	}
	now := time.Now().Unix()
	link, err := q.Invitation(auth.HashToken(token), now)
	if errors.Is(err, sql.ErrNoRows) {
		return link, ErrInvalidLink
	}
	if err != nil {
		return link, err
	}
	if current.ID != "" && current.Email != link.Email {
		return link, ErrDifferentAccount
	}
	if link.NewUser && !link.CanCreate {
		approved, err := q.RegistrationAllowed(link.Email, now)
		if err != nil {
			return link, err
		}
		if !approved {
			return link, ErrInvitationRequired
		}
	}
	return link, nil
}

func (s *Service) PreviewInvitation(current model.User, token string) (model.Invitation, error) {
	return authorizedInvitation(s.db.Queries, current, token)
}

func (s *Service) AcceptInvitation(current model.User, token, name string) (model.AccessResult, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return model.AccessResult{}, err
	}
	defer tx.Rollback()
	link, err := authorizedInvitation(tx.Queries, current, token)
	if err != nil {
		return model.AccessResult{}, err
	}
	if !link.NewUser && current.ID == "" {
		return model.AccessResult{}, ErrSignInRequired
	}
	u := current
	if link.NewUser {
		u.Account, err = auth.Register(tx.Tx, link.Email, name)
		if errors.Is(err, auth.ErrInvalidName) {
			return model.AccessResult{}, ErrInvalidName
		}
		if err != nil {
			return model.AccessResult{}, err
		}
	}
	if link.MenuID != nil {
		if err := joinMenu(tx, *link.MenuID, u); err != nil {
			return model.AccessResult{}, err
		}
	}
	if err := tx.DeleteInvitation(auth.HashToken(token)); err != nil {
		return model.AccessResult{}, err
	}
	if link.NewUser {
		if err := tx.DeleteRegistrationInvitations(u.Email); err != nil {
			return model.AccessResult{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return model.AccessResult{}, err
	}
	return model.AccessResult{User: u, MenuID: link.MenuID}, nil
}

func (s *Service) PendingMenus(u model.User) ([]model.PendingMenu, error) {
	return s.db.PendingMenus(u.Email, u.ID, time.Now().Unix())
}

func (s *Service) AcceptMenu(id string, u model.User) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	exists, err := tx.HasMenuInvitation(id, u.Email, time.Now().Unix())
	if err != nil {
		return err
	}
	if !exists {
		return ErrMenuNotFound
	}
	if err := joinMenu(tx, id, u); err != nil {
		return err
	}
	return tx.Commit()
}

func joinMenu(tx db.Tx, id string, u model.User) error {
	if err := tx.InsertMember(id, u.ID); err != nil {
		return err
	}
	if err := tx.SelectMenu(u.ID, id); err != nil {
		return err
	}
	// Consume every outstanding invitation so old links cannot restore the membership.
	return tx.DeleteMenuInvitations(id, u.Email)
}
