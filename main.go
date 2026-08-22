package main

import (
	"context"
	"database/sql"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/skookum-ua/BlogAggregator/internal/config"
	"github.com/skookum-ua/BlogAggregator/internal/database"
)

type state struct {
	db   *database.Queries
	conf *config.Config
}

type command struct {
	name string
	args []string
}

type commands struct {
	commands map[string]func(*state, command) error
}

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

func (c *commands) run(s *state, cmd command) error {
	f := c.commands[cmd.name]
	err := f(s, cmd)
	if err != nil {
		return err
	}
	return nil
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.commands[name] = f
}

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		err := errors.New("no arguments")
		return err
	}
	_, err := s.db.GetUser(context.Background(), cmd.args[0])
	if err != nil {
		fmt.Printf("No such user registered: %s\n", cmd.args[0])
		return err
	}
	err = s.conf.SetUser(cmd.args[0])
	if err != nil {
		return err
	}
	fmt.Printf("%s\n", s.conf.Username)
	return nil
}

func handlerReset(s *state, cmd command) error {
	err := s.db.ResetUsers(context.Background())
	if err != nil {
		fmt.Printf("Error during reset of db\n")
		return err
	}
	fmt.Printf("Db was successfully reset\n")
	return nil
}

func handlerUsers(s *state, cmd command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return err
	}
	if len(users) == 0{
		err = errors.New("No users")
		return err
	}
	for _, name := range users {

		if name != s.conf.Username{
			fmt.Printf("* %s\n", name)
		}else{
			fmt.Printf("* %s (current)\n", name)
		}
	}
	return nil
}

func handlerAddFeed(s *state, cmd command) error {

	if len(cmd.args) == 0 {
		err := errors.New("no name and url")
		return err
	}
	if len(cmd.args) == 1 {
		err := errors.New("no url")
		return err
	}
	urlParam := sql.NullString{
    String: cmd.args[1],
    Valid:  true,
	}
	nameParam := sql.NullString{
    String: cmd.args[0],
    Valid:  true,
	}
	user, err := s.db.GetUserId(context.Background(), s.conf.Username)
	if err != nil {
		return err
	}
	_, err = s.db.GetUrl(context.Background(), urlParam)
	if err != nil {
		if  errors.Is(err, sql.ErrNoRows) {
			feedid := uuid.New()
			par := database.CreateFeedParams{
				ID:        feedid,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
				Name:      nameParam,
				Url:	   urlParam,
				UserID: uuid.NullUUID{
					UUID:  user,
					Valid: true,
				},

			}
			_, err := s.db.CreateFeed(context.Background(), par)
			if err != nil {
				return err
			}

			par2 := database.CreateFeedFollowParams{
					ID:        uuid.New(),
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
					UserID: user,
					FeedID: feedid,
				}
			s.db.CreateFeedFollow(context.Background(), par2)
			
			fmt.Printf("Feed was created: %s\n", cmd.args[0])
			return nil
		}
		fmt.Printf("Database error: %v\n", err)
		return err
	}
	err = errors.New("User with such name already exist\n")
	return err

}
func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		err := errors.New("no name")
		return err
	}
	_, err := s.db.GetUser(context.Background(), cmd.args[0])
	if err != nil {
		if  errors.Is(err, sql.ErrNoRows) {
			par := database.CreateUserParams{
				ID:        uuid.New(),
				Name:      cmd.args[0],
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}
			_, err := s.db.CreateUser(context.Background(), par)
			if err != nil {
				return err
			}
			err = s.conf.SetUser(cmd.args[0])
			if err != nil {
				return err
			}
			fmt.Printf("User was created: %s\n", cmd.args[0])
			return nil
		}
		fmt.Printf("Database error: %v\n", err)
		return err
	}
	err = errors.New("User with such name already exist\n")
	return err
}

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error){
	rec, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
	if err != nil {
		return nil, err
	}
	rec.Header.Set("Content-Type", "gator")
	client := &http.Client{}
	response, err := client.Do(rec)
	if err != nil {
		return nil, err
	}
	var v RSSFeed
	data, err := io.ReadAll(response.Body)
	xml.Unmarshal(data, &v) 
	cleanTitle := html.UnescapeString(v.Channel.Title)
	v.Channel.Title = cleanTitle
	cleanDescription := html.UnescapeString(v.Channel.Description)
	v.Channel.Description = cleanDescription
	for i, item := range v.Channel.Item {
		userAddress := &v.Channel.Item[i] 
		cleanTitle := html.UnescapeString(item.Title)
		cleanDescription := html.UnescapeString(item.Description)
		userAddress.Title = cleanTitle
		userAddress.Description = cleanDescription
	}
	return &v, nil

}

func handlerAgg(s *state, cmd command) error {
	feed, err:= fetchFeed(context.Background(),"https://www.wagslane.dev/index.xml")
	if err != nil {
		return err
	}
	fmt.Printf("%v", feed)
	return nil
}

func handlerFollowing(s *state, cmd command) error {

	user, err := s.db.GetUserId(context.Background(), s.conf.Username)
	if err != nil {
		return err
	}

	feeds, err := s.db.GetFeedFollowsForUser(context.Background(), user)
	if err != nil {
		return err
	}
	fmt.Printf("User %s following feeds:\n", feeds[0].UserName)
	for _, item := range feeds{
		fmt.Printf("%s\n", item.FeedName.String)
	}
	return nil


}

func handlerFollow(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		err := errors.New("No url")
		return err
	}
	urlParam := sql.NullString{
    String: cmd.args[0],
    Valid:  true,
	}
	feed, err := s.db.GetUrl(context.Background(), urlParam)
	if err != nil {
		return err
	}
	user, err := s.db.GetUserId(context.Background(), s.conf.Username)
	if err != nil {
		return err
	}
	par := database.CreateFeedFollowParams{
				ID:        uuid.New(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
				UserID: user,
				FeedID: feed.ID,
			}
	_, err = s.db.CreateFeedFollow(context.Background(), par)
	if err != nil {
		return err
	}
	return nil
}

func handlerFeeds(s *state, cmd command) error {
	feed, err := s.db.GetFeed(context.Background())
	if err != nil {
		return err
	}
	for _, item := range feed{
		fmt.Printf("name: %s, url: %s, username: %s\n", item.Name.String, item.Url.String, item.Username)
	}
	return nil
}



func main() {
	const dbURL = "postgres://postgres:postgres@localhost:5432/gator"
	conf, err := config.Read()
	if err != nil {
		fmt.Printf("%v\n", err)
	}

	db, err := sql.Open("postgres", dbURL)
	dbQueries := database.New(db)

	var newConf state
	newConf.db = dbQueries
	newConf.conf = &conf

	var newCommands commands
	newCommands.commands = make(map[string]func(*state, command) error)
	newCommands.commands["login"] = handlerLogin
	newCommands.register("register", handlerRegister)
	newCommands.register("reset", handlerReset)
	newCommands.register("users", handlerUsers)
	newCommands.register("agg", handlerAgg)
	newCommands.register("addfeed", handlerAddFeed)
	newCommands.register("feeds", handlerFeeds)
	newCommands.register("follow", handlerFollow)
	newCommands.register("following", handlerFollowing)
	if len(os.Args) < 2 {
		fmt.Printf("no args")
		os.Exit(1)
	}
	var newCommand command
	newCommand.name = os.Args[1]
	newCommand.args = os.Args[2:]
	err = newCommands.run(&newConf, newCommand)
	if err != nil {
		fmt.Printf("%v\n", err)
		os.Exit(1)
	}


}
