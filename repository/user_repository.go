package repository

import (
	"aoi/model"
	"aoi/utils"
	"database/sql"
)

type UserRepository struct {
	db *sql.DB
}

func (r *UserRepository) GetAllUsers() ([]model.User, error) {
	rows, err := r.db.Query("SELECT id, username, role, created_at FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]model.User, 0)
	for rows.Next() {
		var user model.User
		err := rows.Scan(&user.ID, &user.Username, &user.Role)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, nil
}

func (r *UserRepository) GetUserByID(id int) (*model.User, error) {
	var user model.User
	err := r.db.QueryRow("SELECT id, username, password, role FROM users WHERE id = ?", id).Scan(&user.ID, &user.Username, &user.Password, &user.Role)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) CreateUser(user model.User) (*model.User, error) {
	hashedPassword, err := utils.HashPassword(user.Password)
	if err != nil {
		return nil, err
	}
	stmt, err := r.db.Prepare("INSERT INTO users (username, password, role) VALUES (?, ?, ?)")
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	res, err := stmt.Exec(user.Username, hashedPassword, user.Role)
	if err != nil {
		return nil, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}

	newUser, err := r.GetUserByID(int(id))
	if err != nil {
		return nil, err
	}
	return newUser, nil
}
