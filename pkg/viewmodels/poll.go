package viewmodels

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/OpenSlides/openslides-go/datastore/dsmodels"
	"github.com/OpenSlides/openslides-go/datastore/dstypes"
	"github.com/shopspring/decimal"
)

func Poll_ShouldShowChart(poll dsmodels.Poll) bool {
	switch config := poll.Config.(type) {
	case *dsmodels.PollConfigApproval:
		return true
	case *dsmodels.PollConfigSelection:
		return config.DisplayChart == "pie"
	}

	return false
}

type PollResult interface {
	VotesInvalid() int64
	VotesValid() int64
	VotesCast() int64
	VotesEntitledUsers() int64
	VotesEntitledUsersPresent() int64
}

type PollResultApproval struct {
	Yes                  decimal.Decimal `json:"yes"`
	No                   decimal.Decimal `json:"no"`
	Abstain              decimal.Decimal `json:"abstain"`
	Valid                *int            `json:"valid,omitempty"`
	Invalid              int             `json:"invalid"`
	TotalBallots         int             `json:"total_ballots"`
	EntitledUsers        int             `json:"entitled_users"`
	EntitledUsersPresent int             `json:"entitled_users_present"`
}

func (r *PollResultApproval) VotesInvalid() int64 {
	return int64(r.Invalid)
}

func (r *PollResultApproval) VotesValid() int64 {
	if r.Valid != nil {
		return int64(*r.Valid)
	}

	return int64(r.TotalBallots - r.Invalid)
}

func (r *PollResultApproval) VotesCast() int64 {
	return int64(r.TotalBallots)
}

func (r *PollResultApproval) VotesEntitledUsers() int64 {
	return int64(r.EntitledUsers)
}

func (r *PollResultApproval) VotesEntitledUsersPresent() int64 {
	return int64(r.EntitledUsersPresent)
}

func (r *PollResultApproval) RequiredMajority(config *dsmodels.PollConfigApproval) (decimal.Decimal, bool) {
	qualifiedMajority := decimal.Decimal{}
	strictGreater := false
	switch config.RequiredMajority {
	case dstypes.RequiredMajorityAbsoluteMajority:
		strictGreater = true
		qualifiedMajority = r.OneHundredPercentBase(config).Div(decimal.NewFromInt(2))
	case dstypes.RequiredMajorityTwoThirdMajority:
		qualifiedMajority = r.OneHundredPercentBase(config).Mul(decimal.NewFromInt(2)).Div(decimal.NewFromInt(3))
	}

	return qualifiedMajority, strictGreater
}

func (r *PollResultApproval) OneHundredPercentBase(config *dsmodels.PollConfigApproval) decimal.Decimal {
	switch config.OnehundredPercentBase {
	case "yes_no":
		return r.Yes.Add(r.No)
	case "valid", "yes_no_abstain":
		return r.Yes.Add(r.No).Add(r.Abstain)
	}

	return genericOnehundredPercentBase(r, string(config.OnehundredPercentBase))
}

type PollResultSelection struct {
	Options              map[string]decimal.Decimal `json:"-"`
	Nota                 decimal.Decimal            `json:"nota"`
	Abstain              decimal.Decimal            `json:"abstain"`
	Empty                decimal.Decimal            `json:"empty"`
	Valid                *int                       `json:"valid,omitempty"`
	Invalid              int                        `json:"invalid"`
	TotalBallots         int                        `json:"total_ballots"`
	EntitledUsers        int                        `json:"entitled_users"`
	EntitledUsersPresent int                        `json:"entitled_users_present"`
}

func (p *PollResultSelection) UnmarshalJSON(data []byte) error {
	type PollResultSelection_ PollResultSelection

	var aux PollResultSelection_
	if err := json.Unmarshal(data, &aux); err != nil {
		return fmt.Errorf("decode PollResultSelection: %w", err)
	}
	*p = PollResultSelection(aux)

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("decode PollResultSelection raw map: %w", err)
	}

	delete(raw, "nota")
	delete(raw, "abstain")
	delete(raw, "valid")
	delete(raw, "invalid")
	delete(raw, "total_ballots")
	delete(raw, "entitled_users")
	delete(raw, "entitled_users_present")
	delete(raw, "empty")

	p.Options = make(map[string]decimal.Decimal, len(raw))
	for key, value := range raw {
		var d decimal.Decimal
		if err := json.Unmarshal(value, &d); err != nil {
			return fmt.Errorf("decode PollResultSelection option %q: %w", key, err)
		}
		p.Options[key] = d
	}

	return nil
}

func (r *PollResultSelection) VotesInvalid() int64 {
	return int64(r.Invalid)
}

func (r *PollResultSelection) VotesValid() int64 {
	if r.Valid != nil {
		return int64(*r.Valid)
	}

	return int64(r.TotalBallots - r.Invalid)
}

func (r *PollResultSelection) VotesCast() int64 {
	return int64(r.TotalBallots)
}

func (r *PollResultSelection) VotesEntitledUsers() int64 {
	return int64(r.EntitledUsers)
}

func (r *PollResultSelection) VotesEntitledUsersPresent() int64 {
	return int64(r.EntitledUsersPresent)
}

func (r *PollResultSelection) RequiredMajority(config *dsmodels.PollConfigSelection) (decimal.Decimal, bool) {
	qualifiedMajority := decimal.Decimal{}
	strictGreater := false
	oneHundredPercentBase := r.OneHundredPercentBase(config)
	if oneHundredPercentBase.IsZero() {
		return qualifiedMajority, strictGreater
	}

	switch config.RequiredMajority {
	case dstypes.RequiredMajoritySelectionSimpleMajority:
		maxVotes := decimal.Decimal{}
		for _, pollOption := range r.Options {
			if maxVotes.LessThan(pollOption) {
				maxVotes = pollOption
			}
		}
		qualifiedMajority = maxVotes
	case dstypes.RequiredMajoritySelectionAbsoluteMajority:
		strictGreater = true
		qualifiedMajority = oneHundredPercentBase.Div(decimal.NewFromInt(2))
	case dstypes.RequiredMajoritySelectionTwoThirdMajority:
		qualifiedMajority = oneHundredPercentBase.Mul(decimal.NewFromInt(2)).Div(decimal.NewFromInt(3))
	}

	return qualifiedMajority, strictGreater
}

func (r *PollResultSelection) OneHundredPercentBase(config *dsmodels.PollConfigSelection) decimal.Decimal {
	var optionVotes decimal.Decimal
	for _, amount := range r.Options {
		optionVotes = optionVotes.Add(amount)
	}

	switch config.OnehundredPercentBase {
	case dstypes.PollConfigSelection_OnehundredPercentBaseNoGeneral:
		if config.StrikeOut {
			optionVotes = optionVotes.Add(r.Nota)
		}
		return optionVotes
	case dstypes.PollConfigSelection_OnehundredPercentBaseNoNota:
		if config.StrikeOut {
			optionVotes = optionVotes.Add(r.Nota)
		} else {
			optionVotes = optionVotes.Add(r.Empty)
		}
		return optionVotes
	case dstypes.PollConfigSelection_OnehundredPercentBaseNoEmpty:
		optionVotes = optionVotes.Add(r.Nota)
		return optionVotes
	}

	return genericOnehundredPercentBase(r, string(config.OnehundredPercentBase))
}

type PollResultRatingScore struct {
	Options              map[string]decimal.Decimal `json:",inline"`
	Abstain              decimal.Decimal            `json:"abstain"`
	Valid                *int                       `json:"valid,omitempty"`
	Invalid              int                        `json:"invalid"`
	Empty                int                        `json:"empty"`
	TotalBallots         int                        `json:"total_ballots"`
	EntitledUsers        int                        `json:"entitled_users"`
	EntitledUsersPresent int                        `json:"entitled_users_present"`
}

func (p *PollResultRatingScore) UnmarshalJSON(data []byte) error {
	type PollResultRatingScore_ PollResultRatingScore

	var aux PollResultRatingScore_
	if err := json.Unmarshal(data, &aux); err != nil {
		return fmt.Errorf("decode PollResultRatingScore: %w", err)
	}
	*p = PollResultRatingScore(aux)

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("decode PollResultRatingScore raw map: %w", err)
	}

	delete(raw, "abstain")
	delete(raw, "valid")
	delete(raw, "invalid")
	delete(raw, "total_ballots")
	delete(raw, "entitled_users")
	delete(raw, "entitled_users_present")
	delete(raw, "empty")

	p.Options = make(map[string]decimal.Decimal, len(raw))
	for key, value := range raw {
		var d decimal.Decimal
		if err := json.Unmarshal(value, &d); err != nil {
			return fmt.Errorf("decode PollResultRatingScore option %q: %w", key, err)
		}
		p.Options[key] = d
	}

	return nil
}

func (r *PollResultRatingScore) VotesInvalid() int64 {
	return int64(r.Invalid)
}

func (r *PollResultRatingScore) VotesValid() int64 {
	if r.Valid != nil {
		return int64(*r.Valid)
	}

	return int64(r.TotalBallots - r.Invalid)
}

func (r *PollResultRatingScore) VotesCast() int64 {
	return int64(r.TotalBallots)
}

func (r *PollResultRatingScore) VotesEntitledUsers() int64 {
	return int64(r.EntitledUsers)
}

func (r *PollResultRatingScore) VotesEntitledUsersPresent() int64 {
	return int64(r.EntitledUsersPresent)
}

func (r *PollResultRatingScore) RequiredMajority(config *dsmodels.PollConfigRatingScore) (decimal.Decimal, bool) {
	qualifiedMajority := decimal.Decimal{}
	strictGreater := false
	switch config.RequiredMajority {
	case dstypes.RequiredMajoritySelectionSimpleMajority:
		maxVotes := decimal.Decimal{}
		for _, pollOption := range r.Options {
			if maxVotes.LessThan(pollOption) {
				maxVotes = pollOption
			}
		}
		qualifiedMajority = maxVotes
	case dstypes.RequiredMajoritySelectionAbsoluteMajority:
		strictGreater = true
		qualifiedMajority = r.OneHundredPercentBase(config).Div(decimal.NewFromInt(2))
	case dstypes.RequiredMajoritySelectionTwoThirdMajority:
		qualifiedMajority = r.OneHundredPercentBase(config).Mul(decimal.NewFromInt(2)).Div(decimal.NewFromInt(3))
	}

	return qualifiedMajority, strictGreater
}

func (r *PollResultRatingScore) OneHundredPercentBase(config *dsmodels.PollConfigRatingScore) decimal.Decimal {
	// TODO: Add missing bases
	switch config.OnehundredPercentBase {
	}

	return genericOnehundredPercentBase(r, string(config.OnehundredPercentBase))
}

type PollResultRatingApprovalOption struct {
	Yes     decimal.Decimal `json:"yes"`
	No      decimal.Decimal `json:"no"`
	Abstain decimal.Decimal `json:"abstain"`
}

type PollResultRatingApproval struct {
	Options              map[string]PollResultRatingApprovalOption `json:",inline"`
	Abstain              decimal.Decimal                           `json:"abstain"`
	Valid                *int                                      `json:"valid,omitempty"`
	Invalid              int                                       `json:"invalid"`
	Empty                int                                       `json:"empty"`
	TotalBallots         int                                       `json:"total_ballots"`
	EntitledUsers        int                                       `json:"entitled_users"`
	EntitledUsersPresent int                                       `json:"entitled_users_present"`
}

func (p *PollResultRatingApproval) UnmarshalJSON(data []byte) error {
	type PollResultRatingApproval_ PollResultRatingApproval

	var aux PollResultRatingApproval_
	if err := json.Unmarshal(data, &aux); err != nil {
		return fmt.Errorf("decode PollResultRatingApproval: %w", err)
	}
	*p = PollResultRatingApproval(aux)

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("decode PollResultRatingApproval raw map: %w", err)
	}

	delete(raw, "abstain")
	delete(raw, "valid")
	delete(raw, "invalid")
	delete(raw, "total_ballots")
	delete(raw, "entitled_users")
	delete(raw, "entitled_users_present")
	delete(raw, "empty")

	p.Options = make(map[string]PollResultRatingApprovalOption, len(raw))
	for key, value := range raw {
		var opt PollResultRatingApprovalOption
		if err := json.Unmarshal(value, &opt); err != nil {
			return fmt.Errorf("decode PollResultRatingApproval option %q: %w", key, err)
		}
		p.Options[key] = opt
	}

	return nil
}

func (r *PollResultRatingApproval) VotesInvalid() int64 {
	return int64(r.Invalid)
}

func (r *PollResultRatingApproval) VotesValid() int64 {
	if r.Valid != nil {
		return int64(*r.Valid)
	}

	return int64(r.TotalBallots - r.Invalid)
}

func (r *PollResultRatingApproval) VotesCast() int64 {
	return int64(r.TotalBallots)
}

func (r *PollResultRatingApproval) VotesEntitledUsers() int64 {
	return int64(r.EntitledUsers)
}

func (r *PollResultRatingApproval) VotesEntitledUsersPresent() int64 {
	return int64(r.EntitledUsersPresent)
}

func (r *PollResultRatingApproval) RequiredMajority(config *dsmodels.PollConfigRatingApproval, option *dsmodels.PollOption) (decimal.Decimal, bool) {
	qualifiedMajority := decimal.Decimal{}
	strictGreater := false
	switch config.RequiredMajority {
	case dstypes.RequiredMajorityAbsoluteMajority:
		strictGreater = true
		qualifiedMajority = r.OneHundredPercentBase(config, option).Div(decimal.NewFromInt(2))
	case dstypes.RequiredMajorityTwoThirdMajority:
		qualifiedMajority = r.OneHundredPercentBase(config, option).Mul(decimal.NewFromInt(2)).Div(decimal.NewFromInt(3))
	}

	return qualifiedMajority, strictGreater
}

func (r *PollResultRatingApproval) OneHundredPercentBase(config *dsmodels.PollConfigRatingApproval, option *dsmodels.PollOption) decimal.Decimal {
	if option == nil {
		return genericOnehundredPercentBase(r, string(config.OnehundredPercentBase))
	}

	opt, ok := r.Options[strconv.Itoa(option.ID)]
	if !ok {
		if val, ok := option.ContentObjectID.Value(); ok {
			opt = r.Options[val]
		} else if option.Text != "" {
			opt = r.Options["text-"+strconv.Itoa(int(djb2(option.Text)))]
		}
	}
	switch config.OnehundredPercentBase {
	case "yes_no":
		return opt.Yes.Add(opt.No)
	case "yes_no_abstain":
		return opt.Yes.Add(opt.No).Add(opt.Abstain)
	}

	return genericOnehundredPercentBase(r, string(config.OnehundredPercentBase))
}

func genericOnehundredPercentBase(r PollResult, base string) decimal.Decimal {
	switch base {
	case "cast":
		return decimal.NewFromInt(r.VotesCast())
	case "valid":
		return decimal.NewFromInt(r.VotesValid())
	case "entitled":
		return decimal.NewFromInt(r.VotesEntitledUsers())
	case "entitled_present":
		return decimal.NewFromInt(r.VotesEntitledUsersPresent())
	}

	return decimal.Decimal{}
}

func RemapPollResultOptions[V any](resultMap map[string]V, options []dsmodels.PollOption) map[int]V {
	result := map[int]V{}
	for key, val := range resultMap {
		iKey, err := strconv.Atoi(key)
		if err == nil {
			result[iKey] = val
			continue
		}

		if key[:5] == "text-" {
			hash, err := strconv.Atoi(key[5:])
			if err != nil {
				continue
			}

			for _, option := range options {
				if djb2(option.Text) == uint64(hash) {
					result[option.ID] = val
					break
				}
			}
		} else {
			for _, option := range options {
				if objID, ok := option.ContentObjectID.Value(); ok && objID == key {
					result[option.ID] = val
					break
				}
			}
		}
	}

	return result
}

func djb2(str string) uint64 {
	var hash uint64 = 5381
	for i := 0; i < len(str); i++ {
		hash = ((hash << 5) + hash) + uint64(str[i])
	}
	return hash
}

func Poll_EntitledUserIDsSorted(poll dsmodels.Poll, nameOrderSetting dstypes.Meeting_PollProjectionNameOrderFirst) []int {
	meetingUserMap := make(map[int]dsmodels.MeetingUser)
	if poll.EntitledUserIDs != nil {
		for _, entry := range poll.EntitledUserList {
			if mu, isSet := entry.MeetingUser.Value(); isSet {
				meetingUserMap[mu.ID] = mu
			}
		}

		for _, group := range poll.EntitledGroupList {
			for _, mu := range group.MeetingUserList {
				meetingUserMap[mu.UserID] = mu
			}
		}
	} else {
		for _, group := range poll.EntitledGroupList {
			for _, mu := range group.MeetingUserList {
				meetingUserMap[mu.UserID] = mu
			}
		}
	}

	if nameOrderSetting == "" {
		nameOrderSetting = "last_name"
	}

	entitledUserIDs := slices.Collect(maps.Keys(meetingUserMap))
	slices.SortFunc(entitledUserIDs, func(aID, bID int) int {
		muA, aExists := meetingUserMap[aID]
		muB, bExists := meetingUserMap[bID]
		if !aExists || !bExists {
			if !aExists && !bExists {
				return 0
			}
			if !aExists {
				return 1
			}
			return -1
		}

		slAName := ""
		if len(muA.StructureLevelList) > 0 {
			slAName = muA.StructureLevelList[0].Name
		}

		slBName := ""
		if len(muB.StructureLevelList) > 0 {
			slBName = muB.StructureLevelList[0].Name
		}

		if slAName != slBName {
			return strings.Compare(slAName, slBName)
		}

		userA := muA.User
		userB := muB.User
		if nameOrderSetting == "first_name" {
			firstNameA := strings.Trim(userA.Title+" "+userA.FirstName, " ")
			firstNameB := strings.Trim(userB.Title+" "+userB.FirstName, " ")
			if firstNameA != firstNameB {
				return strings.Compare(firstNameA, firstNameB)
			}
			return strings.Compare(userA.LastName, userB.LastName)
		} else {
			if userA.LastName != userB.LastName {
				return strings.Compare(userA.LastName, userB.LastName)
			}
			firstNameA := strings.Trim(userA.Title+" "+userA.FirstName, " ")
			firstNameB := strings.Trim(userB.Title+" "+userB.FirstName, " ")
			return strings.Compare(firstNameA, firstNameB)
		}
	})

	return entitledUserIDs
}
