package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/AcharaChisomSolomon/blog-aggregator-bootdotdev-go/internal/database"
	"github.com/google/uuid"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.arguments) != 1 {
		return errors.New("Login expects <user-name> as an argument alone")
	}

	_, err := s.db.GetUser(context.Background(), cmd.arguments[0])
	if err != nil {
		return fmt.Errorf("'%s' is not registered in database.", cmd.arguments[0])
	}

	if err := s.cfg.SetUser(cmd.arguments[0]); err != nil {
		return err
	}

	fmt.Printf("'%s' has been successfully logged in.\n", s.cfg.CurrentUserName)
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.arguments) != 1 {
		return errors.New("Require the 'username' as an argument alone")
	}

	dbUserParams := database.CreateUserParams{
		Name:      cmd.arguments[0],
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		ID:        uuid.New(),
	}

	user, err := s.db.CreateUser(context.Background(), dbUserParams)
	if err != nil {
		return fmt.Errorf("'%s' is already registered!", dbUserParams.Name)
	}
	if err := s.cfg.SetUser(user.Name); err != nil {
		return err
	}

	fmt.Printf("'%s' successfully registered!\n", user.Name)
	return nil
}

func handlerUsers(s *state, cmd command) error {
	names, err := s.db.GetUsers(context.Background())
	if err != nil {
		return errors.New("Could not fetch users!")
	}

	for _, name := range names {
		if name == s.cfg.CurrentUserName {
			fmt.Printf("* %s (current)\n", name)
		} else {
			fmt.Printf("* %s\n", name)
		}
	}

	return nil
}

func handlerReset(s *state, cmd command) error {
	err := s.db.DeleteUsers(context.Background())
	if err != nil {
		return errors.New("Could not delete users")
	}

	fmt.Println("Users successfully reset")
	return nil
}

func getLoggedInUserID(s *state) (uuid.UUID, error) {
	if s.cfg.CurrentUserName == "" {
		return uuid.UUID{}, errors.New("No logged in User found!")
	}

	user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf(
			"'%s' not found among registered users!", 
			s.cfg.CurrentUserName,
		)
	}

	return user.ID, nil
}
