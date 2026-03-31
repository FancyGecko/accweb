package event

type SessionResultData struct {
	SessionType       string           `json:"sessionType"`
	TrackName         string           `json:"trackName"`
	SessionIndex      int              `json:"sessionIndex"`
	RaceWeekendIndex  int              `json:"raceWeekendIndex"`
	MetaData          string           `json:"metaData"`
	ServerName        string           `json:"serverName"`
	SessionResult     SessionResult    `json:"sessionResult"`
	Laps              []SessionLap     `json:"laps"`
	Penalties         []SessionPenalty `json:"penalties"`
	PostRacePenalties []SessionPenalty `json:"post_race_penalties"`
}

type SessionResult struct {
	BestLap          int                      `json:"bestlap"`
	BestSplits       []int                    `json:"bestSplits"`
	IsWetSession     int                      `json:"isWetSession"`
	Type             int                      `json:"type"`
	LeaderBoardLines []SessionLeaderBoardLine `json:"leaderBoardLines"`
}

type SessionLeaderBoardLine struct {
	Car                     SessionCar    `json:"car"`
	CurrentDriver           SessionDriver `json:"currentDriver"`
	CurrentDriverIndex      int           `json:"currentDriverIndex"`
	Timing                  SessionTiming `json:"timing"`
	MissingMandatoryPitstop int           `json:"missingMandatoryPitstop"`
	DriverTotalTimes        []float64     `json:"driverTotalTimes"`
}

type SessionCar struct {
	CarId       int             `json:"carId"`
	RaceNumber  int             `json:"raceNumber"`
	CarModel    int             `json:"carModel"`
	CupCategory int             `json:"cupCategory"`
	CarGroup    string          `json:"carGroup"`
	TeamName    string          `json:"teamName"`
	Nationality int             `json:"nationality"`
	CarGuid     int64           `json:"carGuid"`
	TeamGuid    int64           `json:"teamGuid"`
	Drivers     []SessionDriver `json:"drivers"`
	BallastKg   int             `json:"ballastKg,omitempty"`
	Restrictor  float64         `json:"restrictor,omitempty"`
}

type SessionDriver struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	ShortName string `json:"shortName"`
	PlayerId  string `json:"playerId"`
}

type SessionTiming struct {
	LastLap     int   `json:"lastLap"`
	LastSplits  []int `json:"lastSplits"`
	BestLap     int   `json:"bestLap"`
	BestSplits  []int `json:"bestSplits"`
	TotalTime   int64 `json:"totalTime"`
	LapCount    int   `json:"lapCount"`
	LastSplitId int   `json:"lastSplitId"`
}

type SessionLap struct {
	CarId          int   `json:"carId"`
	DriverIndex    int   `json:"driverIndex"`
	Laptime        int   `json:"laptime"`
	IsValidForBest bool  `json:"isValidForBest"`
	Splits         []int `json:"splits"`
}

type SessionPenalty struct {
	CarId          int    `json:"carId"`
	DriverIndex    int    `json:"driverIndex"`
	Reason         string `json:"reason"`
	Penalty        string `json:"penalty"`
	PenaltyValue   int    `json:"penaltyValue"`
	ViolationInLap int    `json:"violationInLap"`
	ClearedInLap   int    `json:"clearedInLap"`
}

type EventInstanceSessionResults struct {
	EventBase
	EventInstanceBase
	ResultFile string            `json:"resultFile"`
	Results    SessionResultData `json:"results"`
}

func EmmitEventInstanceSessionResults(eib EventInstanceBase, filename string, results SessionResultData) {
	Emmit(EventInstanceSessionResults{
		EventBase:         eventBase("instance_session_results"),
		EventInstanceBase: eib,
		ResultFile:        filename,
		Results:           results,
	})
}
