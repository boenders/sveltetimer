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

func (r userRepositoryImpl) createUser(ctx context.Context, user userModel) (*ent.User, error) {
	return r.entClient.User.
		Create().
		SetWorktime(user.Worktime).
		SetBreaktime(user.Breaktime).
		SetWorkdays(user.Workdays).
		SetAnonymousUser(user.AnonymousUser).
		Save(ctx)
}

func (r userRepositoryImpl) getUser(ctx context.Context, userid uuid.UUID) (*ent.User, error) {
	return r.entClient.User.Get(ctx, userid)
}

func (r userRepositoryImpl) modifyUser(ctx context.Context, user userModel) (*ent.User, error) {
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
	return updateBuilder.Save(ctx)
}

func (r userRepositoryImpl) deleteUser(ctx context.Context, userid uuid.UUID) error {
	return r.entClient.User.DeleteOneID(userid).Exec(ctx)
}
