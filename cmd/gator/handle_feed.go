package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/AcharaChisomSolomon/blog-aggregator-bootdotdev-go/internal/database"
	"github.com/google/uuid"
)

func parseFlexibleDate(dateStr string) (time.Time, error) {
    formats := []string{
        time.RFC1123Z,
        time.RFC1123,
        time.RFC3339,
        time.RFC822,
    }

    for _, layout := range formats {
        if t, err := time.Parse(layout, dateStr); err == nil {
            return t, nil
        }
    }

    return time.Time{}, fmt.Errorf("could not parse date %q with known formats", dateStr)
}

func scrapeFeeds(s *state) error {
	nextFeedInfo, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}

	if err := s.db.MarkFeedFetched(context.Background(), nextFeedInfo.ID); err != nil {
		return err
	}

	feed, err := fetchFeed(context.Background(), nextFeedInfo.Url)
	if err != nil {
		return err
	}

	for _, blog := range feed.Channel.Item {
		date, dateErr := parseFlexibleDate(blog.PubDate)

		_, err := s.db.CreatePost(
			context.Background(),
			database.CreatePostParams{
				ID: uuid.New(),
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
				Title:       blog.Title,
				Url:         blog.Link,
				Description: sql.NullString{
					String: blog.Description,
					Valid:  blog.Description != "",
				},
				PublishedAt: sql.NullTime{
					Time:  date,
					Valid: dateErr == nil,
				},
				FeedID: nextFeedInfo.ID,
			},
		)
		if err != nil {
			if strings.Contains(
				err.Error(), 
				"duplicate key value violates unique constraint",
				) {
				continue
			} else {
				log.Printf("%v\n", err)
			}
		}
	}

	return nil
}

func handlerAgg(s *state, cmd command) error {
	if len(cmd.arguments) != 1 {
		return errors.New("requires argument <time_between_reqs>!")
	}

	timeBetweenReqs, err := time.ParseDuration(cmd.arguments[0])
	if err != nil {
		return err
	}

	fmt.Printf("Collecting feeds every %v\n", timeBetweenReqs)

	ticker := time.NewTicker(timeBetweenReqs)
	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}
}

func handlerBrowse(s *state, cmd command, user database.User) error {
	limit := 2
	if len(cmd.arguments) >= 1 {
		if val, err := strconv.Atoi(cmd.arguments[0]); err != nil {
			return errors.New("argument, if provided should be an integer!")
		} else {
			limit = val
		}
	}

	posts, err := s.db.GetPostsForUser(
		context.Background(),
		database.GetPostsForUserParams{
			UserID: user.ID,
			Limit:  int32(limit),
		},
	)
	if err != nil {
		return err
	}

	fmt.Println("Your Posts:")
	for _, post := range posts {
		fmt.Printf(
			"  - Title: %s; Description: %s; URL: %s\n",
			post.Title,
			post.Description.String,
			post.Url,
		)
	}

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
