package main

import (
	"errors"
	"fmt"
)


func handlerLogin(s *state, cmd command) error {
	if len(cmd.arguments) == 0 {
		return errors.New("Login expects a <user-name>")
	}

	if err := s.cfg.SetUser(cmd.arguments[0]); err != nil {
		return err
	}

	fmt.Printf("'%s' has been logged in and set in the database.\n", s.cfg.CurrentUserName)
	return nil
}

