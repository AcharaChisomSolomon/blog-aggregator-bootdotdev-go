package main

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/AcharaChisomSolomon/blog-aggregator-bootdotdev-go/internal/config"
	"github.com/AcharaChisomSolomon/blog-aggregator-bootdotdev-go/internal/database"
	_ "github.com/lib/pq"
)

type state struct {
	cfg *config.Config
	db  *database.Queries
}

func main() {
	cfg := config.Read()
	currentState := state{cfg: &cfg}

	db, err := sql.Open("postgres", cfg.DbURL)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	currentState.db = database.New(db)

	cliCommands := commands{cliCommands: map[string]func(*state, command) error{}}
	cliCommands.register("login", handlerLogin)
	cliCommands.register("register", handlerRegister)
	cliCommands.register("reset", handlerReset)
	cliCommands.register("users", handlerUsers)
	cliCommands.register("agg", handlerAgg)
	cliCommands.register("feeds", handlerFeeds)
	cliCommands.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cliCommands.register("follow", middlewareLoggedIn(handlerFollowFeed))
	cliCommands.register("following", middlewareLoggedIn(handlerFollowing))
	cliCommands.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	cliCommands.register("browse", middlewareLoggedIn(handlerBrowse))

	if len(os.Args) < 2 {
		fmt.Println("no command given!!!")
		os.Exit(1)
	}

	currentCommand := command{name: os.Args[1], arguments: os.Args[2:]}
	if err := cliCommands.run(&currentState, currentCommand); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
