package command

import (
	"fmt"
	"sort"
	"strconv"

	"github.com/muhammadnabeelmehmood/redis-clone-golang/internal/protocol"
	"github.com/muhammadnabeelmehmood/redis-clone-golang/internal/storage"
)

func (r *Registry) registerSortedSetCommands() {
	r.register("ZADD", executeZAdd, 4, -1)
	r.register("ZREM", executeZRem, 3, -1)
	r.register("ZSCORE", executeZScore, 3, 3)
	r.register("ZRANK", executeZRank, 3, 3)
	r.register("ZRANGE", executeZRange, 4, 5)
	r.register("ZCARD", executeZCard, 2, 2)
	r.register("ZCOUNT", executeZCount, 4, 4)
}

func getOrCreateSortedSet(ctx *Context, key string) (*storage.Entry, *protocol.RESPValue) {
	entry := ctx.Store.Get(key)
	if entry == nil {
		entry = storage.NewSortedSetEntry()
		ctx.Store.Set(key, entry)
		return entry, nil
	}

	if entry.DataType != storage.TypeSortedSet {
		return nil, protocol.ErrWrongType
	}
	return entry, nil
}

func executeZAdd(ctx *Context, args []string) *protocol.RESPValue {
	if (len(args)-2)%2 != 0 {
		return protocol.ErrWrongNumberOfArgs("ZADD")
	}

	entry, errResp := getOrCreateSortedSet(ctx, args[1])
	if errResp != nil {
		return errResp
	}

	sortedSet := entry.AsSortedSet()
	var addedCount int64

	for i := 2; i < len(args); i += 2 {
		score, err := strconv.ParseFloat(args[i], 64)
		if err != nil {
			return protocol.NewError("ERR value is not a valid float")
		}
		member := args[i+1]

		if sortedSet.Add(member, score) {
			addedCount++
		}
	}

	return protocol.NewInteger(addedCount)
}

func executeZRem(ctx *Context, args []string) *protocol.RESPValue {
	entry := ctx.Store.Get(args[1])
	if entry == nil {
		return protocol.NewInteger(0)
	}

	if entry.DataType != storage.TypeSortedSet {
		return protocol.ErrWrongType
	}

	sortedSet := entry.AsSortedSet()
	var removedCount int64

	for _, member := range args[2:] {
		if sortedSet.Remove(member) {
			removedCount++
		}
	}

	if sortedSet.Len() == 0 {
		ctx.Store.Delete(args[1])
	}

	return protocol.NewInteger(removedCount)
}

func executeZScore(ctx *Context, args []string) *protocol.RESPValue {
	entry := ctx.Store.Get(args[1])
	if entry == nil {
		return protocol.NewNullBulkString()
	}

	if entry.DataType != storage.TypeSortedSet {
		return protocol.ErrWrongType
	}

	score, exists := entry.AsSortedSet().Score(args[2])
	if !exists {
		return protocol.NewNullBulkString()
	}

	return protocol.NewBulkString(strconv.FormatFloat(score, 'g', -1, 64))
}

func executeZRank(ctx *Context, args []string) *protocol.RESPValue {
	entry := ctx.Store.Get(args[1])
	if entry == nil {
		return protocol.NewNullBulkString()
	}

	if entry.DataType != storage.TypeSortedSet {
		return protocol.ErrWrongType
	}

	sortedSet := entry.AsSortedSet()
	targetMember := args[2]

	if _, exists := sortedSet.Score(targetMember); !exists {
		return protocol.NewNullBulkString()
	}

	sortedMembers := getSortedMembers(sortedSet)
	for rank, member := range sortedMembers {
		if member.Member == targetMember {
			return protocol.NewInteger(int64(rank))
		}
	}

	return protocol.NewNullBulkString()
}

func executeZRange(ctx *Context, args []string) *protocol.RESPValue {
	entry := ctx.Store.Get(args[1])
	if entry == nil {
		return protocol.NewArray([]*protocol.RESPValue{})
	}

	if entry.DataType != storage.TypeSortedSet {
		return protocol.ErrWrongType
	}

	startIdx, err := strconv.Atoi(args[2])
	if err != nil {
		return protocol.ErrNotInteger
	}

	stopIdx, err := strconv.Atoi(args[3])
	if err != nil {
		return protocol.ErrNotInteger
	}

	withScores := len(args) == 5 && args[4] == "WITHSCORES"

	sortedSet := entry.AsSortedSet()
	sortedMembers := getSortedMembers(sortedSet)
	memberCount := len(sortedMembers)

	if startIdx < 0 {
		startIdx = memberCount + startIdx
	}
	if stopIdx < 0 {
		stopIdx = memberCount + stopIdx
	}

	if startIdx < 0 {
		startIdx = 0
	}
	if stopIdx >= memberCount {
		stopIdx = memberCount - 1
	}

	if startIdx > stopIdx || startIdx >= memberCount {
		return protocol.NewArray([]*protocol.RESPValue{})
	}

	elements := make([]*protocol.RESPValue, 0)
	for i := startIdx; i <= stopIdx; i++ {
		elements = append(elements, protocol.NewBulkString(sortedMembers[i].Member))
		if withScores {
			scoreStr := strconv.FormatFloat(sortedMembers[i].Score, 'g', -1, 64)
			elements = append(elements, protocol.NewBulkString(scoreStr))
		}
	}

	return protocol.NewArray(elements)
}

func executeZCard(ctx *Context, args []string) *protocol.RESPValue {
	entry := ctx.Store.Get(args[1])
	if entry == nil {
		return protocol.NewInteger(0)
	}

	if entry.DataType != storage.TypeSortedSet {
		return protocol.ErrWrongType
	}

	return protocol.NewInteger(int64(entry.AsSortedSet().Len()))
}

func executeZCount(ctx *Context, args []string) *protocol.RESPValue {
	entry := ctx.Store.Get(args[1])
	if entry == nil {
		return protocol.NewInteger(0)
	}

	if entry.DataType != storage.TypeSortedSet {
		return protocol.ErrWrongType
	}

	minScore, maxScore, err := parseScoreRange(args[2], args[3])
	if err != nil {
		return protocol.NewError("ERR min or max is not a float")
	}

	var count int64
	for _, score := range entry.AsSortedSet().Members {
		if score >= minScore && score <= maxScore {
			count++
		}
	}

	return protocol.NewInteger(count)
}

func getSortedMembers(ss *storage.SortedSet) []storage.SortedSetMember {
	members := make([]storage.SortedSetMember, 0, len(ss.Members))
	for member, score := range ss.Members {
		members = append(members, storage.SortedSetMember{
			Member: member,
			Score:  score,
		})
	}

	sort.Slice(members, func(i, j int) bool {
		if members[i].Score != members[j].Score {
			return members[i].Score < members[j].Score
		}
		return members[i].Member < members[j].Member
	})

	return members
}

func parseScoreRange(minStr, maxStr string) (float64, float64, error) {
	var minScore, maxScore float64
	var err error

	switch minStr {
	case "-inf":
		minScore = -1e18
	case "+inf":
		minScore = 1e18
	default:
		minScore, err = strconv.ParseFloat(minStr, 64)
		if err != nil {
			return 0, 0, fmt.Errorf("invalid min score: %s", minStr)
		}
	}

	switch maxStr {
	case "-inf":
		maxScore = -1e18
	case "+inf":
		maxScore = 1e18
	default:
		maxScore, err = strconv.ParseFloat(maxStr, 64)
		if err != nil {
			return 0, 0, fmt.Errorf("invalid max score: %s", maxStr)
		}
	}

	return minScore, maxScore, nil
}
