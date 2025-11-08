package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/CloudComputingTeamProject/NoodleHead-F25/web/twitter/twitter"
	"github.com/valyala/fasthttp"
)

var teamName = os.Getenv("TEAM_NAME")
var teamAccountID = os.Getenv("TEAM_ACCOUNT_ID")

// RequestParams holds the parsed query parameters
type RequestParams struct {
	UserID  string // The user ID, must be a valid integer
	Type    string // enum: "reply", "retweet", or "both"
	Phrase  string
	Hashtag string
}

// HandleHealthRequest handles the /twitter/health endpoint
func HandleHealthRequest(ctx *fasthttp.RequestCtx) {
	ctx.SetStatusCode(fasthttp.StatusOK)
	ctx.WriteString("OK")
}

// HandleTwitterRequest handles the /twitter endpoint
func HandleTwitterRequest(ctx *fasthttp.RequestCtx) {
	// Parse and validate query parameters
	params, err := parseQueryParams(ctx)
	if err != nil {
		respondInvalid(ctx)
		return
	}

	// Get all users that have interactions with the query user
	connectedUserIDs, err := twitter.GetConnectedUserIDs(params.UserID)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		ctx.WriteString("Database error")
		return
	}

	// If no connected users found, return empty results
	if len(connectedUserIDs) == 0 {
		respondWithResults(ctx, []twitter.UserResult{})
		return
	}

	// Fetch all contact tweets between the query user and connected users
	// We fetch "both" types here to have all contacts for grouping by user
	allContacts, err := twitter.GetContactTweetsForUsers(params.UserID, connectedUserIDs, "both")
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		ctx.WriteString("Database error")
		return
	}

	// Filter contacts by the requested type for finding the latest contact
	var typeFilteredContacts []twitter.ContactTweet
	if params.Type == "both" {
		typeFilteredContacts = allContacts
	} else {
		typeFilteredContacts = make([]twitter.ContactTweet, 0, len(allContacts))
		for _, c := range allContacts {
			if c.ContactType == params.Type {
				typeFilteredContacts = append(typeFilteredContacts, c)
			}
		}
	}

	// Group all contacts by the other user involved in each contact
	contactsByUser := make(map[string][]twitter.ContactTweet)
	for i := range allContacts {
		contact := &allContacts[i]

		// Determine who the "other user" is in this contact
		var otherUser string
		if contact.FromUser == params.UserID {
			otherUser = contact.ToUser
		} else {
			otherUser = contact.FromUser
		}
		contactsByUser[otherUser] = append(contactsByUser[otherUser], *contact)
	}

	latestContactByUser := GetLatestContactTweetByUser(typeFilteredContacts, params.UserID, params.Type)

	interactionScores, err := twitter.GetInteractionScores(params.UserID, connectedUserIDs)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		ctx.WriteString("Database error")
		return
	}

	// Parallel fetch user info and hashtags
	var allUserInfo map[string]twitter.UserInfo
	var allUserHashtags map[string]map[string]int
	var userInfoErr, hashtagsErr error
	var wg sync.WaitGroup

	wg.Add(2)

	// Fetch user info in parallel
	go func() {
		defer wg.Done()
		allUserInfo, userInfoErr = twitter.GetUserInfo(connectedUserIDs)
	}()

	// Fetch hashtags in parallel
	go func() {
		defer wg.Done()
		allUserIDs := make([]string, 0, len(connectedUserIDs)+1)
		allUserIDs = append(allUserIDs, params.UserID)
		allUserIDs = append(allUserIDs, connectedUserIDs...)
		allUserHashtags, hashtagsErr = twitter.GetUserHashtags(allUserIDs)
	}()

	wg.Wait()

	if userInfoErr != nil {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		ctx.WriteString("Database error")
		return
	}

	if hashtagsErr != nil {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		ctx.WriteString("Database error")
		return
	}

	// Calculate scores for each connected user and build results
	var results []twitter.UserResult
	for otherUser := range contactsByUser {
		userContacts := contactsByUser[otherUser]

		// Get the interaction score
		interactionScore := interactionScores[otherUser]

		// Calculate hashtag similarity score
		hashtagScore := twitter.CalculateHashtagScore(params.UserID, otherUser, allUserHashtags)

		// Calculate keywords score based on phrase and hashtag matches
		keywordsScore := twitter.CalculateKeywordsScore(userContacts, params.Phrase, params.Hashtag, params.Type)

		// Compute final score as the product of all three scores
		finalScore := twitter.CalculateFinalScore(interactionScore, hashtagScore, keywordsScore)

		// Skip users with zero final score
		if finalScore == 0 {
			continue
		}

		latestContact, exists := latestContactByUser[otherUser]
		if !exists {
			continue
		}

		// Get user info from the pre-fetched map
		screenName := ""
		description := ""
		if userInfo, exists := allUserInfo[otherUser]; exists {
			screenName = userInfo.ScreenName
			description = userInfo.Description
		}

		// Add this user to the results
		results = append(results, twitter.UserResult{
			UserID:           otherUser,
			ScreenName:       screenName,
			Description:      description,
			ContactTweetText: latestContact.TweetText,
			Score:            finalScore,
		})
	}

	// Sort results by score (DESC), then by user ID (DESC) for ties
	sort.Slice(results, func(i, j int) bool {
		if results[i].Score != results[j].Score {
			return results[i].Score > results[j].Score
		}
		userIDi, _ := strconv.ParseInt(results[i].UserID, 10, 64)
		userIDj, _ := strconv.ParseInt(results[j].UserID, 10, 64)
		return userIDi > userIDj
	})

	respondWithResults(ctx, results)
}

// GetLatestContactTweetByUser finds the latest contact tweet for each user with queried user.
func GetLatestContactTweetByUser(contacts []twitter.ContactTweet, queryUser, contactType string) map[string]*twitter.ContactTweet {

	// Map of other user ID to their latest contact tweet with the queried user
	latestContact := make(map[string]*twitter.ContactTweet)

	for i := range contacts {
		c := &contacts[i]

		var otherUser string

		// Check if this contact involves both users
		if c.FromUser == queryUser {
			otherUser = c.ToUser
		} else if c.ToUser == queryUser {
			otherUser = c.FromUser
		} else {
			continue
		}

		// Filter by contact type if not "both"
		if contactType != "both" && c.ContactType != contactType {
			continue
		}

		// Update latest based on timestamp, then tweet ID for tie-breaking
		current, exists := latestContact[otherUser]
		if !exists {
			latestContact[otherUser] = c
		} else if c.TweetTimestamp > current.TweetTimestamp {
			latestContact[otherUser] = c
		} else if c.TweetTimestamp == current.TweetTimestamp {

			// Tie-break by tweet ID (higher ID is more recent)
			cID, _ := strconv.ParseInt(c.TweetID, 10, 64)
			currentID, _ := strconv.ParseInt(current.TweetID, 10, 64)
			if cID > currentID {
				latestContact[otherUser] = c
			}
		}
	}

	return latestContact
}

func parseQueryParams(ctx *fasthttp.RequestCtx) (*RequestParams, error) {
	args := ctx.QueryArgs()

	// Extract and validate user_id, must be a valid integer
	userID := string(args.Peek("user_id"))
	if userID == "" {
		return nil, fmt.Errorf("missing user_id")
	}
	if _, err := strconv.ParseInt(userID, 10, 64); err != nil {
		return nil, fmt.Errorf("invalid user_id: must be an integer")
	}

	// Extract and validate type, must be "reply", "retweet", or "both"
	contactType := string(args.Peek("type"))
	if contactType != "reply" && contactType != "retweet" && contactType != "both" {
		return nil, fmt.Errorf("invalid type")
	}

	// Extract phrase
	phrase := string(args.Peek("phrase"))

	// Extract and validate hashtag
	hashtag := string(args.Peek("hashtag"))
	if hashtag == "" {
		return nil, fmt.Errorf("missing hashtag")
	}

	return &RequestParams{
		UserID:  userID,
		Type:    contactType,
		Phrase:  phrase,
		Hashtag: hashtag,
	}, nil
}

// respondInvalid sends an invalid request response
func respondInvalid(ctx *fasthttp.RequestCtx) {
	ctx.SetContentType("text/plain; charset=utf-8")
	ctx.SetStatusCode(fasthttp.StatusOK)
	response := fmt.Sprintf("%s,%s\nINVALID", teamName, teamAccountID)
	ctx.WriteString(response)
}

// respondWithResults formats and sends the results response
func respondWithResults(ctx *fasthttp.RequestCtx, results []twitter.UserResult) {
	ctx.SetContentType("text/plain; charset=utf-8")
	ctx.SetStatusCode(fasthttp.StatusOK)

	var sb strings.Builder

	// Write header with team info
	sb.WriteString(fmt.Sprintf("%s,%s\n", teamName, teamAccountID))

	// Write each result as a tab-separated row
	for i, result := range results {
		sb.WriteString(fmt.Sprintf("%s\t%s\t%s\t%s",
			result.UserID,
			result.ScreenName,
			result.Description,
			result.ContactTweetText))

		// Add newline between rows
		if i < len(results)-1 {
			sb.WriteString("\n")
		}
	}

	ctx.WriteString(sb.String())
}

func requestHandler(ctx *fasthttp.RequestCtx) {
	path := string(ctx.Path())

	switch path {
	case "/twitter":
		HandleTwitterRequest(ctx)
	case "/twitter/health":
		HandleHealthRequest(ctx)
	default:
		ctx.SetStatusCode(fasthttp.StatusNotFound)
		ctx.WriteString("Not Found")
	}
}

func main() {
	port := flag.Int("port", 8080, "Port to listen on")
	quiet := flag.Bool("q", false, "Quiet mode")
	flag.Parse()

	// In quiet mode, discard all log output
	if *quiet {
		log.SetOutput(io.Discard)
	}

	log.Println("Connecting to database...")

	// Initialize MySQL database
	if err := twitter.InitDatabase(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer twitter.CloseDatabase()

	// Preheat cache from JSON files
	if err := twitter.PreheatHighInteractionUsersCache("web/twitter/user_info.json", "web/twitter/user_hashtags.json"); err != nil {
		log.Fatalf("Failed to preheat cache: %v", err)
	}

	fmt.Printf("twitter service started on port %d\n", *port)
	log.Fatal(fasthttp.ListenAndServe(fmt.Sprintf(":%d", *port), requestHandler))
}
