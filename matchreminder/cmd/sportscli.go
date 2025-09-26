package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/spf13/cobra"
)

type Event struct {
	IDEvent       string  `json:"idEvent"`
	StrEvent      string  `json:"strEvent"`
	StrSeason     string  `json:"strSeason"`
	StrHomeTeam   string  `json:"strHomeTeam"`
	StrAwayTeam   string  `json:"strAwayTeam"`
	DateEvent     string  `json:"dateEvent"`
	StrTime       string  `json:"strTime"`
	StrTimestamp  string  `json:"strTimestamp"`
	IntHomeScore  *string `json:"intHomeScore"` 
	IntAwayScore  *string `json:"intAwayScore"`
	StrStatus     string  `json:"strStatus"`
	StrVenue      string  `json:"strVenue"`
	StrHomeBadge  string  `json:"strHomeTeamBadge"`
	StrAwayBadge  string  `json:"strAwayTeamBadge"`
}

type EventResponse struct {
	Events []Event `json:"events"`
}
func to_ist(t string) string {
	utc,err := time.Parse("15:04:05",t)
	if err != nil {
		return "invalid time"
	}
	istTime:= utc.Add(5*time.Hour + 30* time.Minute)

	return istTime.Format("15:04:05")
}
var mancity = &cobra.Command{
	Use: "mancity",
	Short: "A pop up notification that reminds the match is going to start",

	Run: GetInfoNotifyAndSetNext,
}

func GetInfoNotifyAndSetNext(cmd *cobra.Command, args[]string) {
	res,err := http.Get("https://www.thesportsdb.com/api/v1/json/123/eventsnext.php?id=133613")
	if err != nil {
		log.Fatal(err)
	}
	body,err := io.ReadAll(res.Body)
	res.Body.Close()

	if err != nil {
		log.Fatal(err)
	}
	if res.StatusCode > 299 {
		log.Fatalf("Response failed with status code: %d and\nbody: %s\n", res.StatusCode, body)
	}
	
	var data EventResponse
	if err:= json.Unmarshal(body,&data); err != nil {
		log.Fatal(err)
	}

	for _, e := range data.Events {
		fmt.Println("---")
		fmt.Printf("Match: %s (%s vs %s)\n", e.StrEvent, e.StrHomeTeam, e.StrAwayTeam)
		fmt.Printf("Date: %s %s IST at %s\n", e.DateEvent, to_ist(e.StrTime), e.StrVenue)
		fmt.Printf("Status: %s\n", e.StrStatus)

		if e.IntHomeScore != nil && e.IntAwayScore != nil {
			fmt.Printf("Score: %s - %s\n", *e.IntHomeScore, *e.IntAwayScore)
		} else {
			fmt.Println("Score: Not available yet")
		}

		fmt.Println("---")
	}

	
}

func init(){
	rootCmd.AddCommand(mancity)
}