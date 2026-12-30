package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/AcharaChisomSolomon/blog-aggregator-bootdotdev-go/internal/database"
	"github.com/google/uuid"
)

func handlerAgg(s *state, cmd command) error {
	feed, err := fetchFeed(
		context.Background(),
		"https://www.wagslane.dev/index.xml",
	)
	if err != nil {
		return err
	}

	fmt.Printf("%+v\n", feed)
	return nil
}

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.arguments) != 2 {
		return errors.New("requires argument <name> and <url>")
	}

	feedParams := database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.arguments[0],
		Url:       cmd.arguments[1],
		UserID:    user.ID,
	}
	feed, err := s.db.CreateFeed(context.Background(), feedParams)
	if err != nil {
		return err
	}

	fmt.Println("Feed successfully created: ")
	fmt.Printf("%#v\n", feed)

	if err := handlerFollowFeed(
		s, 
		command{
			name: "addfeed", 
			arguments: []string{feed.Url},
		},
		user,
		); err != nil {
		return err
	}

	return nil
}

func handlerFeeds(s *state, cmd command) error {
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return err
	}

	for _, f := range feeds {
		fmt.Printf(
			"  - feedName: %s; feedURL: %s; UserName: %s\n", 
			f.FeedName, f.FeedUrl, f.UserName)
	}
	
	return nil
}

func getFeedId(s *state, feedURL string) (uuid.UUID, error) {
	feed, err := s.db.GetFeedByURL(context.Background(), feedURL)
	if err != nil {
		return  uuid.UUID{}, err
	}
	return feed.ID, nil
}

func handlerFollowFeed(s *state, cmd command, user database.User) error {
	if len(cmd.arguments) != 1 {
		return errors.New("requires argument <url>!")
	}

	feedID, err := getFeedId(s, cmd.arguments[0])
	if err != nil {
		return err
	}

	feed_follow_param, err := s.db.CreateFeedFollow(
		context.Background(), 
		database.CreateFeedFollowParams{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			UserID:    user.ID,
			FeedID:    feedID,
		},
	)

	fmt.Printf(
		"You '%s' have successfully followed %s!", 
		feed_follow_param.UserName,
		feed_follow_param.FeedName,
	)

	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	feedsParam, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}

	fmt.Println("Your feeds: ")
	for _, feed := range feedsParam {
		fmt.Printf("  feedName: %s; creator: %s\n", feed.FeedName, feed.UserName)
	}

	return nil
}

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
		if err != nil {
			return err
		}
		return handler(s, cmd, user)
	}
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.arguments) != 1 {
		return errors.New("requires <url> as argument!")
	}

	feedID, err := getFeedId(s, cmd.arguments[0])
	if err != nil {
		return err
	}

	if err := s.db.DeleteFeedFollowForUser(
		context.Background(), 
		database.DeleteFeedFollowForUserParams{
			UserID: user.ID,
			FeedID: feedID,
		},
	); err != nil {
		return err
	}

	fmt.Println("")

	return nil
}
