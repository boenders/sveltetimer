package usersapi

import (
	"context"

	"github.com/boeders/svelte-timer-backend/ent"
	"github.com/google/uuid"
)

func NewRepository(client *ent.Client) userRepository {
	return userRepositoryImpl{client}
}

type userRepositoryImpl struct {
	entClient *ent.Client
}

func (r userRepositoryImpl) createUser(user userModel) (*ent.User, error) {
	return r.entClient.User.
		Create().
		SetWorktime(user.Worktime).
		SetBreaktime(user.Breaktime).
		SetWorkdays(user.Workdays).
		SetAnonymousUser(user.AnonymousUser).
		Save(context.Background())
}

func (r userRepositoryImpl) getUser(userid uuid.UUID) (*ent.User, error) {
	return r.entClient.User.Get(context.Background(), userid)
}

func (r userRepositoryImpl) modifyUser(user userModel) (*ent.User, error) {
	updateBuilder := r.entClient.User.UpdateOneID(user.ID)
	if user.Worktime != "" {
		updateBuilder = updateBuilder.SetWorktime(user.Worktime)
	}
	if user.Breaktime != "" {
		updateBuilder = updateBuilder.SetBreaktime(user.Breaktime)
	}
	if user.Workdays != 0 {
		updateBuilder = updateBuilder.SetWorkdays(user.Workdays)
	}
	return updateBuilder.Save(context.Background())
}

func (r userRepositoryImpl) deleteUser(userid uuid.UUID) error {
	return r.entClient.User.DeleteOneID(userid).Exec(context.Background())
}
