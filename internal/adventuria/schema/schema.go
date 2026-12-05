package schema

const (
	CollectionPlayers         = "players"
	CollectionPlayersProgress = "players_progress"
	CollectionPlayerStats     = "player_stats"
	CollectionActions         = "actions"
	CollectionCells           = "cells"
	CollectionItems           = "items"
	CollectionEffects         = "effects"
	CollectionInventory       = "inventory"
	CollectionSettings        = "settings"
	CollectionSeasons         = "seasons"
	CollectionWorlds          = "worlds"
	CollectionReviews         = "reviews"
	CollectionReviewsFiles    = "reviews_files"
	CollectionsOutbox         = "outbox"
	CollectionActionEvents    = "action_events"
	CollectionNPCs            = "npcs"
	CollectionNPCBehaviors    = "npc_behaviors"
	CollectionPlayerEvents    = "player_events"
	CollectionPlayerTasks     = "player_tasks"
	CollectionPlayerActions   = "player_actions"

	CollectionActivities     = "activities"
	CollectionCompanies      = "companies"
	CollectionPlatforms      = "platforms"
	CollectionGenres         = "genres"
	CollectionTags           = "tags"
	CollectionThemes         = "themes"
	CollectionGameTypes      = "game_types"
	CollectionActivityFilter = "activity_filter"
	CollectionHowLongToBeat  = "howlongtobeat"
	CollectionSteamSpy       = "steam_spy"
	CollectionCheapshark     = "cheapshark"

	CollectionActivitiesPlatforms  = "activities_platforms"
	CollectionActivitiesDevelopers = "activities_developers"
	CollectionActivitiesPublishers = "activities_publishers"
	CollectionActivitiesGenres     = "activities_genres"
	CollectionActivitiesTags       = "activities_tags"
	CollectionActivitiesThemes     = "activities_themes"
)

var PlayerSchema = struct {
	Id               string
	Disabled         string
	Debug            string
	Name             string
	Avatar           string
	Color            string
	Twitch           string
	YouTube          string
	YouTubeChannelId string
	IsStreamLive     string
}{
	Id:               "id",
	Name:             "name",
	Disabled:         "disabled",
	Debug:            "debug",
	Avatar:           "avatar",
	Color:            "color",
	Twitch:           "twitch",
	YouTube:          "youtube",
	YouTubeChannelId: "youtube_channel_id",
	IsStreamLive:     "is_stream_live",
}

var PlayerProgressSchema = struct {
	Id                string
	Player            string
	Season            string
	CurrentWorld      string
	LastAction        string
	CanMove           string
	Points            string
	Balance           string
	Energy            string
	MaxEnergyLimit    string
	CellsPassed       string
	IsInJail          string
	DropsInARow       string
	ItemWheelsCount   string
	MaxInventorySlots string
	Stats             string
	ClearStats        string
}{
	Id:                "id",
	Player:            "player",
	Season:            "season",
	CurrentWorld:      "current_world",
	LastAction:        "last_action",
	CanMove:           "can_move",
	Points:            "points",
	Balance:           "balance",
	Energy:            "energy",
	MaxEnergyLimit:    "max_energy_limit",
	CellsPassed:       "cells_passed",
	IsInJail:          "is_in_jail",
	DropsInARow:       "drops_in_a_row",
	ItemWheelsCount:   "item_wheels_count",
	MaxInventorySlots: "max_inventory_slots",
	Stats:             "stats",
	ClearStats:        "clear_stats",
}

var SeasonSchema = struct {
	Id              string
	Name            string
	Slug            string
	SeasonDateStart string
	SeasonDateEnd   string
}{
	Id:              "id",
	Name:            "name",
	Slug:            "slug",
	SeasonDateStart: "season_date_start",
	SeasonDateEnd:   "season_date_end",
}

var ActionSchema = struct {
	Id          string
	Player      string
	Cell        string
	RootAction  string
	Status      string
	Activity    string
	Review      string
	CellsPassed string
	State       string
}{
	Id:          "id",
	Player:      "player",
	Cell:        "cell",
	RootAction:  "root_action",
	Status:      "status",
	Activity:    "activity",
	Review:      "review",
	CellsPassed: "cells_passed",
	State:       "state",
}

var ActivitySchema = struct {
	Id               string
	IdDb             string
	Type             string
	Name             string
	Slug             string
	ReleaseDate      string
	Platforms        string
	Developers       string
	Publishers       string
	Genres           string
	Tags             string
	Themes           string
	GameType         string
	SteamAppId       string
	SteamAppPrice    string
	HltbId           string
	HltbCampaignTime string
	Cover            string
	CoverAlt         string
	Checksum         string
}{
	Id:               "id",
	IdDb:             "id_db",
	Type:             "type",
	Name:             "name",
	Slug:             "slug",
	ReleaseDate:      "release_date",
	Platforms:        "platforms",
	Developers:       "developers",
	Publishers:       "publishers",
	Genres:           "genres",
	Tags:             "tags",
	Themes:           "themes",
	GameType:         "game_type",
	SteamAppId:       "steam_app_id",
	SteamAppPrice:    "steam_app_price",
	HltbId:           "hltb_id",
	HltbCampaignTime: "hltb_campaign_time",
	Cover:            "cover",
	CoverAlt:         "cover_alt",
	Checksum:         "checksum",
}

var HowLongToBeatSchema = struct {
	Id       string
	IdDb     string
	Name     string
	Year     string
	Campaign string
}{
	Id:       "id",
	IdDb:     "id_db",
	Name:     "name",
	Year:     "year",
	Campaign: "campaign",
}

var InventorySchema = struct {
	Id             string
	Activated      string
	Player         string
	Item           string
	IsActive       string
	AppliedEffects string
}{
	Id:             "id",
	Activated:      "activated",
	Player:         "player",
	Item:           "item",
	IsActive:       "is_active",
	AppliedEffects: "applied_effects",
}

var ItemSchema = struct {
	Id                string
	Disabled          string
	Name              string
	Slug              string
	Icon              string
	Effects           string
	DeleteTriggers    string
	Order             string
	IsUsingSlot       string
	IsActiveByDefault string
	CanDrop           string
	IsRollable        string
	Description       string
	Type              string
	Price             string
}{
	Id:                "id",
	Disabled:          "disabled",
	Name:              "name",
	Slug:              "slug",
	Icon:              "icon",
	Effects:           "effects",
	DeleteTriggers:    "delete_triggers",
	Order:             "order",
	IsUsingSlot:       "is_using_slot",
	IsActiveByDefault: "is_active_by_default",
	CanDrop:           "can_drop",
	IsRollable:        "is_rollable",
	Description:       "description",
	Type:              "type",
	Price:             "price",
}

var EffectSchema = struct {
	Id      string
	Name    string
	Type    string
	Payload string
}{
	Id:      "id",
	Name:    "name",
	Type:    "type",
	Payload: "payload",
}

var CellSchema = struct {
	Id                       string
	Disabled                 string
	Sort                     string
	Type                     string
	World                    string
	Filter                   string
	AudioPreset              string
	Icon                     string
	Name                     string
	Points                   string
	DoneEnergyConsume        string
	DropEnergyConsume        string
	Coins                    string
	Description              string
	Color                    string
	AverageCampaignTime      string
	CantDrop                 string
	CantReroll               string
	IsSafeDrop               string
	IsCustomFilterNotAllowed string
	IsChangeGameNotAllowed   string
	DontGiveItemWheel        string
	Payload                  string
}{
	Id:                       "id",
	Disabled:                 "disabled",
	Sort:                     "sort",
	Type:                     "type",
	World:                    "world",
	Filter:                   "filter",
	AudioPreset:              "audio_preset",
	Icon:                     "icon",
	Name:                     "name",
	Points:                   "points",
	DoneEnergyConsume:        "done_energy_consume",
	DropEnergyConsume:        "drop_energy_consume",
	Coins:                    "coins",
	Description:              "description",
	Color:                    "color",
	AverageCampaignTime:      "average_campaign_time",
	CantDrop:                 "cant_drop",
	CantReroll:               "cant_reroll",
	IsSafeDrop:               "is_safe_drop",
	IsCustomFilterNotAllowed: "is_custom_filter_not_allowed",
	IsChangeGameNotAllowed:   "is_change_game_not_allowed",
	DontGiveItemWheel:        "dont_give_item_wheel",
	Payload:                  "payload",
}

var SettingsSchema = struct {
	Id                    string
	EventEnded            string
	CurrentSeason         string
	CurrentDay            string
	BlockAllActions       string
	EnergyDefault         string
	MaxEnergyLimitDefault string
	EnergyPerDay          string
	MaxInventorySlots     string
	DropsToJail           string

	IgdbFilterGameTypes           string
	IgdbFilterPlatforms           string
	IgdbFilterFirstReleaseDateMin string
	IgdbFilterFirstReleaseDateMax string

	IgdbGamesParsed         string
	DisableIgdbParser       string
	DisableIgdbGamesParser  string
	DisableSteamParser      string
	DisableCheapsharkParser string
	DisableHltbParser       string
	DisableRefreshHltbTime  string
	KillParser              string
	IgdbForceUpdateGames    string
}{
	Id:                            "id",
	EventEnded:                    "event_ended",
	CurrentSeason:                 "current_season",
	CurrentDay:                    "current_day",
	BlockAllActions:               "block_all_actions",
	EnergyDefault:                 "energy_default",
	MaxEnergyLimitDefault:         "max_energy_limit_default",
	EnergyPerDay:                  "energy_per_day",
	MaxInventorySlots:             "max_inventory_slots",
	DropsToJail:                   "drops_to_jail",
	IgdbFilterGameTypes:           "igdb_filter_game_types",
	IgdbFilterPlatforms:           "igdb_filter_platforms",
	IgdbFilterFirstReleaseDateMin: "igdb_filter_first_release_date_min",
	IgdbFilterFirstReleaseDateMax: "igdb_filter_first_release_date_max",
	IgdbGamesParsed:               "igdb_games_parsed",
	DisableIgdbParser:             "disable_igdb_parser",
	DisableIgdbGamesParser:        "disable_igdb_games_parser",
	DisableSteamParser:            "disable_steam_parser",
	DisableCheapsharkParser:       "disable_cheapshark_parser",
	DisableHltbParser:             "disable_hltb_parser",
	DisableRefreshHltbTime:        "disable_refresh_hltb_time",
	KillParser:                    "kill_parser",
	IgdbForceUpdateGames:          "igdb_force_update_games",
}

var ActivitiesPlatformsSchema = struct {
	Id       string
	Activity string
	Platform string
}{
	Id:       "id",
	Activity: "activity",
	Platform: "platform",
}

var ActivitiesDevelopersSchema = struct {
	Id        string
	Activity  string
	Developer string
}{
	Id:        "id",
	Activity:  "activity",
	Developer: "developer",
}

var ActivitiesPublishersSchema = struct {
	Id        string
	Activity  string
	Publisher string
}{
	Id:        "id",
	Activity:  "activity",
	Publisher: "publisher",
}

var ActivitiesGenresSchema = struct {
	Id       string
	Activity string
	Genre    string
}{
	Id:       "id",
	Activity: "activity",
	Genre:    "genre",
}

var ActivitiesTagsSchema = struct {
	Id       string
	Activity string
	Tag      string
}{
	Id:       "id",
	Activity: "activity",
	Tag:      "tag",
}

var ActivitiesThemesSchema = struct {
	Id       string
	Activity string
	Theme    string
}{
	Id:       "id",
	Activity: "activity",
	Theme:    "theme",
}

var PlatformSchema = struct {
	Id       string
	IdDb     string
	Name     string
	Checksum string
}{
	Id:       "id",
	IdDb:     "id_db",
	Name:     "name",
	Checksum: "checksum",
}

var CompanySchema = struct {
	Id       string
	IdDb     string
	Name     string
	Checksum string
}{
	Id:       "id",
	IdDb:     "id_db",
	Name:     "name",
	Checksum: "checksum",
}

var TagSchema = struct {
	Id       string
	IdDb     string
	Name     string
	Checksum string
}{
	Id:       "id",
	IdDb:     "id_db",
	Name:     "name",
	Checksum: "checksum",
}

var GenreSchema = struct {
	Id       string
	IdDb     string
	Name     string
	Checksum string
}{
	Id:       "id",
	IdDb:     "id_db",
	Name:     "name",
	Checksum: "checksum",
}

var ThemeSchema = struct {
	Id       string
	IdDb     string
	Name     string
	Checksum string
}{
	Id:       "id",
	IdDb:     "id_db",
	Name:     "name",
	Checksum: "checksum",
}

var GameTypeSchema = struct {
	Id       string
	IdDb     string
	Name     string
	Checksum string
}{
	Id:       "id",
	IdDb:     "id_db",
	Name:     "name",
	Checksum: "checksum",
}

var WorldSchema = struct {
	Id                string
	Name              string
	Slug              string
	Sort              string
	IsLoop            string
	IsDefaultWorld    string
	TransitionToWorld string
	Effects           string
}{
	Id:                "id",
	Name:              "name",
	Slug:              "slug",
	Sort:              "sort",
	IsLoop:            "is_loop",
	IsDefaultWorld:    "is_default_world",
	TransitionToWorld: "transition_to_world",
	Effects:           "effects",
}

var ActivityFilterSchema = struct {
	Id              string
	Type            string
	Name            string
	Platforms       string
	PlatformsStrict string
	GameTypes       string
	Developers      string
	Publishers      string
	Genres          string
	Tags            string
	Themes          string
	MinPrice        string
	MaxPrice        string
	ReleaseDateFrom string
	ReleaseDateTo   string
	MinCampaignTime string
	MaxCampaignTime string
	Activities      string
}{
	Id:              "id",
	Type:            "type",
	Name:            "name",
	Platforms:       "platforms",
	PlatformsStrict: "platforms_strict",
	GameTypes:       "game_types",
	Developers:      "developers",
	Publishers:      "publishers",
	Genres:          "genres",
	Tags:            "tags",
	Themes:          "themes",
	MinPrice:        "min_price",
	MaxPrice:        "max_price",
	ReleaseDateFrom: "release_date_from",
	ReleaseDateTo:   "release_date_to",
	MinCampaignTime: "min_campaign_time",
	MaxCampaignTime: "max_campaign_time",
	Activities:      "activities",
}

var ReviewSchema = struct {
	Id      string
	Comment string
	Score   string
	Files   string
}{
	Id:      "id",
	Comment: "comment",
	Score:   "score",
	Files:   "files",
}

var OutboxSchema = struct {
	Id      string
	Type    string
	Payload string
	Status  string
}{
	Id:      "id",
	Type:    "type",
	Payload: "payload",
	Status:  "status",
}

var PlayerStatsSchema = struct {
	Id           string
	Player       string
	Season       string
	Activities   string
	CellsPassed  string
	Drops        string
	Rerolls      string
	WasInJail    string
	ItemsUsed    string
	DiceRolls    string
	MaxDiceRoll  string
	WheelsRolled string
}{
	Id:           "id",
	Player:       "player",
	Season:       "season",
	Activities:   "activities",
	CellsPassed:  "cells_passed",
	Drops:        "drops",
	Rerolls:      "rerolls",
	WasInJail:    "was_in_jail",
	ItemsUsed:    "items_used",
	DiceRolls:    "dice_rolls",
	MaxDiceRoll:  "max_dice_roll",
	WheelsRolled: "wheels_rolled",
}

var CheapSharkSchema = struct {
	Id    string
	IdDb  string
	Name  string
	Price string
}{
	Id:    "id",
	IdDb:  "id_db",
	Name:  "name",
	Price: "price",
}

var SteamSpySchema = struct {
	Id    string
	IdDb  string
	Name  string
	Price string
}{
	Id:    "id",
	IdDb:  "id_db",
	Name:  "name",
	Price: "price",
}

var ActionEventsSchema = struct {
	Id         string
	Name       string
	Type       string
	ActionType string
	Value      string
}{
	Id:         "id",
	Name:       "name",
	Type:       "type",
	ActionType: "action_type",
	Value:      "value",
}

var NPCsSchema = struct {
	Id                string
	Name              string
	Avatar            string
	Color             string
	Behavior          string
	ActionEvent       string
	Effects           string
	CurrentWorld      string
	CurrentCell       string
	CellsPassed       string
	ShiftInterval     string
	NextShiftChangeAt string
	Description       string
}{
	Id:                "id",
	Name:              "name",
	Avatar:            "avatar",
	Color:             "color",
	Behavior:          "behavior",
	ActionEvent:       "action_event",
	Effects:           "effects",
	CurrentWorld:      "current_world",
	CurrentCell:       "current_cell",
	CellsPassed:       "cells_passed",
	ShiftInterval:     "shift_interval",
	NextShiftChangeAt: "next_shift_change_at",
	Description:       "description",
}

var NPCBehaviorsSchema = struct {
	Id      string
	Name    string
	Type    string
	Payload string
	Data    string
}{
	Id:      "id",
	Name:    "name",
	Type:    "type",
	Payload: "payload",
	Data:    "data",
}

var ReviewsFilesSchema = struct {
	Id   string
	File string
}{
	Id:   "id",
	File: "file",
}

var PlayerEventsSchema = struct {
	Id      string
	Player  string
	Season  string
	Type    string
	Action  string
	Payload string
}{
	Id:      "id",
	Player:  "player",
	Season:  "season",
	Type:    "type",
	Action:  "action",
	Payload: "payload",
}

var PlayerTasksSchema = struct {
	Id        string
	Completed string
	Progress  string
	Type      string
	Trigger   string
	Payload   string
}{
	Id:        "id",
	Completed: "completed",
	Progress:  "progress",
	Type:      "type",
	Trigger:   "trigger",
	Payload:   "payload",
}

var PlayerActionsSchema = struct {
	Id          string
	Player      string
	Action      string
	NPC         string
	ActionEvent string
	Type        string
	Payload     string
}{
	Id:          "id",
	Player:      "player",
	Action:      "action",
	NPC:         "npc",
	ActionEvent: "action_event",
	Type:        "type",
	Payload:     "payload",
}
