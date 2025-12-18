package repository

import (
	"context"
	"database/sql"
	"time"

	db "go-user-api/db/sqlc"
)

type UserRepository struct {
	q *db.Queries
}

func NewUserRepository(dbConn *sql.DB) *UserRepository {
	return &UserRepository{
		q: db.New(dbConn),
	}
}

// Create user in DB
func (r *UserRepository) CreateUser(ctx context.Context, name string, dob string) (db.User, error) {
	parsedDob, err := time.Parse("2006-01-02", dob)
	if err != nil {
		return db.User{}, err
	}

	return r.q.CreateUser(ctx, db.CreateUserParams{
		Name: name,
		Dob:  parsedDob,
	})
}
//  GET Users By Id 
func (r *UserRepository) GetUserByID(ctx context.Context, id int32) (db.User, error) {
	return r.q.GetUserByID(ctx, id)
}
// GET All Users in DB
func (r *UserRepository) GetAllUsers(ctx context.Context) ([]db.User, error) {
	return r.q.ListUsers(ctx)
}
// Update user
func (r *UserRepository) UpdateUser(
	ctx context.Context,
	id int32,
	name string,
	dob string,
) (db.User, error) {

	parsedDob, err := time.Parse("2006-01-02", dob)
	if err != nil {
		return db.User{}, err
	}

	return r.q.UpdateUser(ctx, db.UpdateUserParams{
		ID:   id,
		Name: name,
		Dob:  parsedDob,
	})
}

// Delete user
func (r *UserRepository) DeleteUser(ctx context.Context, id int32) error {
	return r.q.DeleteUser(ctx, id)
}



