package hypixel

import (
	"context"
	"net/url"
	"strconv"
)

// GetPlayerData returns the data of a player, including game stats. Requires an API key.
//
// https://api.hypixel.net/#tag/Player-Data/paths/~1v2~1player/get
func (c *Client) GetPlayerData(ctx context.Context, uuid string) (Response, error) {
	return c.Get(ctx, Request{Path: "player", Query: url.Values{"uuid": {uuid}}, Auth: true})
}

// GetRecentGames returns the games a player played recently. Requires an API key.
//
// https://api.hypixel.net/#tag/Player-Data/paths/~1v2~1recentgames/get
func (c *Client) GetRecentGames(ctx context.Context, uuid string) (Response, error) {
	return c.Get(ctx, Request{Path: "recentgames", Query: url.Values{"uuid": {uuid}}, Auth: true})
}

// GetStatus returns the current online status of a player. Requires an API key.
//
// https://api.hypixel.net/#tag/Player-Data/paths/~1v2~1status/get
func (c *Client) GetStatus(ctx context.Context, uuid string) (Response, error) {
	return c.Get(ctx, Request{Path: "status", Query: url.Values{"uuid": {uuid}}, Auth: true})
}

// GetGuild returns a guild by its id, a member's UUID or its name. Requires an API key.
//
// https://api.hypixel.net/#tag/Player-Data/paths/~1v2~1guild/get
func (c *Client) GetGuild(ctx context.Context, id, player, name string) (Response, error) {
	return c.Get(ctx, Request{Path: "guild", Query: url.Values{"id": {id}, "player": {player}, "name": {name}}, Auth: true})
}

// GetGamesInformation returns information about Hypixel games.
//
// https://api.hypixel.net/#tag/Resources/paths/~1v2~1resources~1games/get
func (c *Client) GetGamesInformation(ctx context.Context) (Response, error) {
	return c.Get(ctx, Request{Path: "resources/games"})
}

// GetAchievements returns all achievements.
//
// https://api.hypixel.net/#tag/Resources/paths/~1v2~1resources~1achievements/get
func (c *Client) GetAchievements(ctx context.Context) (Response, error) {
	return c.Get(ctx, Request{Path: "resources/achievements"})
}

// GetChallenges returns all challenges.
//
// https://api.hypixel.net/#tag/Resources/paths/~1v2~1resources~1challenges/get
func (c *Client) GetChallenges(ctx context.Context) (Response, error) {
	return c.Get(ctx, Request{Path: "resources/challenges"})
}

// GetQuests returns all quests.
//
// https://api.hypixel.net/#tag/Resources/paths/~1v2~1resources~1quests/get
func (c *Client) GetQuests(ctx context.Context) (Response, error) {
	return c.Get(ctx, Request{Path: "resources/quests"})
}

// GetGuildAchievements returns all guild achievements.
//
// https://api.hypixel.net/#tag/Resources/paths/~1v2~1resources~1guilds~1achievements/get
func (c *Client) GetGuildAchievements(ctx context.Context) (Response, error) {
	return c.Get(ctx, Request{Path: "resources/guilds/achievements"})
}

// GetVanityPets returns all vanity pets.
//
// https://api.hypixel.net/#tag/Resources/paths/~1v2~1resources~1vanity~1pets/get
func (c *Client) GetVanityPets(ctx context.Context) (Response, error) {
	return c.Get(ctx, Request{Path: "resources/vanity/pets"})
}

// GetVanityCompanions returns all vanity companions.
//
// https://api.hypixel.net/#tag/Resources/paths/~1v2~1resources~1vanity~1companions/get
func (c *Client) GetVanityCompanions(ctx context.Context) (Response, error) {
	return c.Get(ctx, Request{Path: "resources/vanity/companions"})
}

// GetResourcePacks returns the active resource packs for the latest Minecraft versions.
//
// https://api.hypixel.net/#tag/Resources/paths/~1v2~1resources~1packs/get
func (c *Client) GetResourcePacks(ctx context.Context) (Response, error) {
	return c.Get(ctx, Request{Path: "resources/packs"})
}

// GetSkyBlockCollections returns the SkyBlock collections.
//
// https://api.hypixel.net/#tag/SkyBlock/paths/~1v2~1resources~1skyblock~1collections/get
func (c *Client) GetSkyBlockCollections(ctx context.Context) (Response, error) {
	return c.Get(ctx, Request{Path: "resources/skyblock/collections"})
}

// GetSkyBlockSkills returns the SkyBlock skills.
//
// https://api.hypixel.net/#tag/SkyBlock/paths/~1v2~1resources~1skyblock~1skills/get
func (c *Client) GetSkyBlockSkills(ctx context.Context) (Response, error) {
	return c.Get(ctx, Request{Path: "resources/skyblock/skills"})
}

// GetSkyBlockItems returns the SkyBlock items.
//
// https://api.hypixel.net/#tag/SkyBlock/paths/~1v2~1resources~1skyblock~1items/get
func (c *Client) GetSkyBlockItems(ctx context.Context) (Response, error) {
	return c.Get(ctx, Request{Path: "resources/skyblock/items"})
}

// GetSkyBlockElectionAndMayor returns the current SkyBlock mayor and ongoing election.
//
// https://api.hypixel.net/#tag/SkyBlock/paths/~1v2~1resources~1skyblock~1election/get
func (c *Client) GetSkyBlockElectionAndMayor(ctx context.Context) (Response, error) {
	return c.Get(ctx, Request{Path: "resources/skyblock/election"})
}

// GetSkyBlockCurrentBingoEvent returns the current SkyBlock bingo event and its goals.
//
// https://api.hypixel.net/#tag/SkyBlock/paths/~1v2~1resources~1skyblock~1bingo/get
func (c *Client) GetSkyBlockCurrentBingoEvent(ctx context.Context) (Response, error) {
	return c.Get(ctx, Request{Path: "resources/skyblock/bingo"})
}

// GetSkyBlockNews returns the SkyBlock news.
//
// https://api.hypixel.net/#tag/SkyBlock/paths/~1v2~1skyblock~1news/get
func (c *Client) GetSkyBlockNews(ctx context.Context) (Response, error) {
	return c.Get(ctx, Request{Path: "skyblock/news"})
}

// GetAuctions returns auctions by auction UUID, player UUID or profile UUID; pass exactly one. Requires an API key.
//
// https://api.hypixel.net/#tag/SkyBlock/paths/~1v2~1skyblock~1auction/get
func (c *Client) GetAuctions(ctx context.Context, uuid, player, profile string) (Response, error) {
	return c.Get(ctx, Request{Path: "skyblock/auction", Query: url.Values{"uuid": {uuid}, "player": {player}, "profile": {profile}}, Auth: true})
}

// GetActiveAuctions returns a page of the active auctions, most recently updated first.
//
// https://api.hypixel.net/#tag/SkyBlock/paths/~1v2~1skyblock~1auctions/get
func (c *Client) GetActiveAuctions(ctx context.Context, page int) (Response, error) {
	return c.Get(ctx, Request{Path: "skyblock/auctions", Query: url.Values{"page": {strconv.Itoa(page)}}})
}

// GetRecentlyEndedAuctions returns the auctions that ended in the last 60 seconds.
//
// https://api.hypixel.net/#tag/SkyBlock/paths/~1v2~1skyblock~1auctions_ended/get
func (c *Client) GetRecentlyEndedAuctions(ctx context.Context) (Response, error) {
	return c.Get(ctx, Request{Path: "skyblock/auctions_ended"})
}

// GetBazaar returns the bazaar products with their buy and sell summaries and quick status.
//
// https://api.hypixel.net/#tag/SkyBlock/paths/~1v2~1skyblock~1bazaar/get
func (c *Client) GetBazaar(ctx context.Context) (Response, error) {
	return c.Get(ctx, Request{Path: "skyblock/bazaar"})
}

// GetProfileByUUID returns a SkyBlock profile. Requires an API key.
//
// https://api.hypixel.net/#tag/SkyBlock/paths/~1v2~1skyblock~1profile/get
func (c *Client) GetProfileByUUID(ctx context.Context, profile string) (Response, error) {
	return c.Get(ctx, Request{Path: "skyblock/profile", Query: url.Values{"profile": {profile}}, Auth: true})
}

// GetProfilesByPlayer returns the SkyBlock profiles of a player. Requires an API key.
//
// https://api.hypixel.net/#tag/SkyBlock/paths/~1v2~1skyblock~1profiles/get
func (c *Client) GetProfilesByPlayer(ctx context.Context, uuid string) (Response, error) {
	return c.Get(ctx, Request{Path: "skyblock/profiles", Query: url.Values{"uuid": {uuid}}, Auth: true})
}

// GetMuseumData returns the museum data of all members of a SkyBlock profile. Requires an API key.
//
// https://api.hypixel.net/#tag/SkyBlock/paths/~1v2~1skyblock~1museum/get
func (c *Client) GetMuseumData(ctx context.Context, profile string) (Response, error) {
	return c.Get(ctx, Request{Path: "skyblock/museum", Query: url.Values{"profile": {profile}}, Auth: true})
}

// GetGardenData returns the garden data of a SkyBlock profile. Requires an API key.
//
// https://api.hypixel.net/#tag/SkyBlock/paths/~1v2~1skyblock~1garden/get
func (c *Client) GetGardenData(ctx context.Context, profile string) (Response, error) {
	return c.Get(ctx, Request{Path: "skyblock/garden", Query: url.Values{"profile": {profile}}, Auth: true})
}

// GetBingoData returns the bingo data of a player for the events they participated in. Requires an API key.
//
// https://api.hypixel.net/#tag/SkyBlock/paths/~1v2~1skyblock~1bingo/get
func (c *Client) GetBingoData(ctx context.Context, uuid string) (Response, error) {
	return c.Get(ctx, Request{Path: "skyblock/bingo", Query: url.Values{"uuid": {uuid}}, Auth: true})
}

// GetActiveOrUpcomingFireSales returns the active or upcoming SkyBlock fire sales.
//
// https://api.hypixel.net/#tag/SkyBlock/paths/~1v2~1skyblock~1firesales/get
func (c *Client) GetActiveOrUpcomingFireSales(ctx context.Context) (Response, error) {
	return c.Get(ctx, Request{Path: "skyblock/firesales"})
}

// GetCurrentlyActivePublicHouses returns the currently active public houses. Requires an API key.
//
// https://api.hypixel.net/#tag/Housing/paths/~1v2~1housing~1active/get
func (c *Client) GetCurrentlyActivePublicHouses(ctx context.Context) (Response, error) {
	return c.Get(ctx, Request{Path: "housing/active", Auth: true})
}

// GetSpecificHouseInformation returns information about a house. Requires an API key.
//
// https://api.hypixel.net/#tag/Housing/paths/~1v2~1housing~1house/get
func (c *Client) GetSpecificHouseInformation(ctx context.Context, house string) (Response, error) {
	return c.Get(ctx, Request{Path: "housing/house", Query: url.Values{"house": {house}}, Auth: true})
}

// GetSpecificPlayerPublicHouses returns the public houses of a player. Requires an API key.
//
// https://api.hypixel.net/#tag/Housing/paths/~1v2~1housing~1houses/get
func (c *Client) GetSpecificPlayerPublicHouses(ctx context.Context, player string) (Response, error) {
	return c.Get(ctx, Request{Path: "housing/houses", Query: url.Values{"player": {player}}, Auth: true})
}

// GetActiveNetworkBoosters returns the active network boosters. Requires an API key.
//
// https://api.hypixel.net/#tag/Other/paths/~1v2~1boosters/get
func (c *Client) GetActiveNetworkBoosters(ctx context.Context) (Response, error) {
	return c.Get(ctx, Request{Path: "boosters", Auth: true})
}

// GetCurrentPlayerCounts returns the current player counts. Requires an API key.
//
// https://api.hypixel.net/#tag/Other/paths/~1v2~1counts/get
func (c *Client) GetCurrentPlayerCounts(ctx context.Context) (Response, error) {
	return c.Get(ctx, Request{Path: "counts", Auth: true})
}

// GetCurrentLeaderboards returns the current leaderboards. Requires an API key.
//
// https://api.hypixel.net/#tag/Other/paths/~1v2~1leaderboards/get
func (c *Client) GetCurrentLeaderboards(ctx context.Context) (Response, error) {
	return c.Get(ctx, Request{Path: "leaderboards", Auth: true})
}

// GetPunishmentStatistics returns the punishment statistics. Requires an API key.
//
// https://api.hypixel.net/#tag/Other/paths/~1v2~1punishmentstats/get
func (c *Client) GetPunishmentStatistics(ctx context.Context) (Response, error) {
	return c.Get(ctx, Request{Path: "punishmentstats", Auth: true})
}
