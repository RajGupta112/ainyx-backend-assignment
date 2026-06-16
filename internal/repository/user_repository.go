package repository

import (
	"context"

	"user-api/db/sqlc"
)


type UserRepository struct {
	Queries *sqlc.Queries
}


func NewUserRepository(db *DB) *UserRepository {

	return &UserRepository{
		Queries: sqlc.New(db.Pool),
	}
}



func (r *UserRepository) CreateUser(
	ctx context.Context,
	arg sqlc.CreateUserParams,

) (sqlc.User, error) {

	return r.Queries.CreateUser(ctx, arg)
}



func (r *UserRepository) GetUser(
	ctx context.Context,
	id int32,

) (sqlc.User, error) {

	return r.Queries.GetUserByID(ctx, id)
}



func (r *UserRepository) GetUsers(
	ctx context.Context,

) ([]sqlc.User, error) {

	return r.Queries.GetUsers(ctx)
}



func (r *UserRepository) UpdateUser(
	ctx context.Context,
	arg sqlc.UpdateUserParams,

) (sqlc.User, error) {

	return r.Queries.UpdateUser(ctx, arg)
}



func (r *UserRepository) DeleteUser(
	ctx context.Context,
	id int32,

) error {

	return r.Queries.DeleteUser(ctx, id)
}