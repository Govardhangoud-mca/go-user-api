package service
import "time"
import (
	"context"
	db "go-user-api/db/sqlc"
	"go-user-api/internal/repository"
)

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

// CreateUser service function
func (s *UserService) CreateUser(ctx context.Context, name string, dob string) (db.User, error) {
	return s.repo.CreateUser(ctx, name, dob)
}
func CalculateAge(dob time.Time) int {
	now := time.Now()
	age := now.Year() - dob.Year()

	// If birthday hasn't occurred yet this year, subtract 1
	if now.YearDay() < dob.YearDay() {
		age--
	}

	return age
}
func (s *UserService) GetUserByID(ctx context.Context, id int32) (db.User, int, error) {
	user, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		return db.User{}, 0, err
	}

	age := CalculateAge(user.Dob)
	return user, age, nil
}
//   To Calculate all users by age and id 
func (s *UserService) GetAllUsers(ctx context.Context) ([]map[string]interface{}, error) {
	users, err := s.repo.GetAllUsers(ctx)
	if err != nil {
		return nil, err
	}

	var result []map[string]interface{}

	for _, user := range users {
		age := CalculateAge(user.Dob)

		result = append(result, map[string]interface{}{
			"id":   user.ID,
			"name": user.Name,
			"dob":  user.Dob.Format("2006-01-02"),
			"age":  age,
		})
	}

	return result, nil
}

// Update user
func (s *UserService) UpdateUser(
	ctx context.Context,
	id int32,
	name string,
	dob string,
) (db.User, error) {
	return s.repo.UpdateUser(ctx, id, name, dob)
}

// Delete user
func (s *UserService) DeleteUser(ctx context.Context, id int32) error {
	return s.repo.DeleteUser(ctx, id)
}


