package parlia

import (
	"errors"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func TestValidatorHeap(t *testing.T) {
	testCases := []struct {
		description string
		k           int64
		validators  []ValidatorItem
		expected    []common.Address
	}{
		{
			description: "normal case",
			k:           2,
			validators: []ValidatorItem{
				{
					address:     common.HexToAddress("0x1"),
					votingPower: new(big.Int).Mul(big.NewInt(300), big.NewInt(1e10)),
					voteAddress: []byte("0x1"),
				},
				{
					address:     common.HexToAddress("0x2"),
					votingPower: new(big.Int).Mul(big.NewInt(200), big.NewInt(1e10)),
					voteAddress: []byte("0x2"),
				},
				{
					address:     common.HexToAddress("0x3"),
					votingPower: new(big.Int).Mul(big.NewInt(100), big.NewInt(1e10)),
					voteAddress: []byte("0x3"),
				},
			},
			expected: []common.Address{
				common.HexToAddress("0x1"),
				common.HexToAddress("0x2"),
			},
		},
		{
			description: "same voting power",
			k:           2,
			validators: []ValidatorItem{
				{
					address:     common.HexToAddress("0x1"),
					votingPower: new(big.Int).Mul(big.NewInt(300), big.NewInt(1e10)),
					voteAddress: []byte("0x1"),
				},
				{
					address:     common.HexToAddress("0x2"),
					votingPower: new(big.Int).Mul(big.NewInt(100), big.NewInt(1e10)),
					voteAddress: []byte("0x2"),
				},
				{
					address:     common.HexToAddress("0x3"),
					votingPower: new(big.Int).Mul(big.NewInt(100), big.NewInt(1e10)),
					voteAddress: []byte("0x3"),
				},
			},
			expected: []common.Address{
				common.HexToAddress("0x1"),
				common.HexToAddress("0x2"),
			},
		},
		{
			description: "zero voting power and k > len(validators)",
			k:           5,
			validators: []ValidatorItem{
				{
					address:     common.HexToAddress("0x1"),
					votingPower: new(big.Int).Mul(big.NewInt(300), big.NewInt(1e10)),
					voteAddress: []byte("0x1"),
				},
				{
					address:     common.HexToAddress("0x2"),
					votingPower: big.NewInt(0),
					voteAddress: []byte("0x2"),
				},
				{
					address:     common.HexToAddress("0x3"),
					votingPower: big.NewInt(0),
					voteAddress: []byte("0x3"),
				},
				{
					address:     common.HexToAddress("0x4"),
					votingPower: big.NewInt(0),
					voteAddress: []byte("0x4"),
				},
			},
			expected: []common.Address{
				common.HexToAddress("0x1"),
			},
		},
		{
			description: "zero voting power and k < len(validators)",
			k:           2,
			validators: []ValidatorItem{
				{
					address:     common.HexToAddress("0x1"),
					votingPower: new(big.Int).Mul(big.NewInt(300), big.NewInt(1e10)),
					voteAddress: []byte("0x1"),
				},
				{
					address:     common.HexToAddress("0x2"),
					votingPower: big.NewInt(0),
					voteAddress: []byte("0x2"),
				},
				{
					address:     common.HexToAddress("0x3"),
					votingPower: big.NewInt(0),
					voteAddress: []byte("0x3"),
				},
				{
					address:     common.HexToAddress("0x4"),
					votingPower: big.NewInt(0),
					voteAddress: []byte("0x4"),
				},
			},
			expected: []common.Address{
				common.HexToAddress("0x1"),
			},
		},
		{
			description: "all zero voting power",
			k:           2,
			validators: []ValidatorItem{
				{
					address:     common.HexToAddress("0x1"),
					votingPower: big.NewInt(0),
					voteAddress: []byte("0x1"),
				},
				{
					address:     common.HexToAddress("0x2"),
					votingPower: big.NewInt(0),
					voteAddress: []byte("0x2"),
				},
				{
					address:     common.HexToAddress("0x3"),
					votingPower: big.NewInt(0),
					voteAddress: []byte("0x3"),
				},
				{
					address:     common.HexToAddress("0x4"),
					votingPower: big.NewInt(0),
					voteAddress: []byte("0x4"),
				},
			},
			expected: []common.Address{},
		},
	}
	for _, tc := range testCases {
		eligibleValidators, _, _ := getTopValidatorsByVotingPower(tc.validators, big.NewInt(tc.k))

		// check
		if len(eligibleValidators) != len(tc.expected) {
			t.Errorf("expected %d, got %d", len(tc.expected), len(eligibleValidators))
		}
		for i := 0; i < len(tc.expected); i++ {
			if eligibleValidators[i] != tc.expected[i] {
				t.Errorf("expected %s, got %s", tc.expected[i].Hex(), eligibleValidators[i].Hex())
			}
		}
	}
}

func TestCollectValidatorElectionInfo(t *testing.T) {
	registry := func(n int) []ValidatorItem {
		items := make([]ValidatorItem, n)
		for i := range items {
			items[i] = ValidatorItem{
				address:     common.BigToAddress(big.NewInt(int64(i + 1))),
				votingPower: big.NewInt(int64(i)),
				voteAddress: []byte{byte(i)},
			}
		}
		return items
	}

	testCases := []struct {
		description string
		total       int
		pageSize    uint64
		offsets     []uint64
	}{
		{description: "empty registry", total: 0, pageSize: 50, offsets: []uint64{0}},
		{description: "less than one page", total: 3, pageSize: 50, offsets: []uint64{0}},
		{description: "exactly one page", total: 50, pageSize: 50, offsets: []uint64{0}},
		{description: "one more than a page", total: 51, pageSize: 50, offsets: []uint64{0, 50}},
		{description: "exactly two pages", total: 100, pageSize: 50, offsets: []uint64{0, 50}},
		{description: "three pages, last one partial", total: 120, pageSize: 50, offsets: []uint64{0, 50, 100}},
		{description: "page size one", total: 4, pageSize: 1, offsets: []uint64{0, 1, 2, 3}},
	}
	for _, tc := range testCases {
		all := registry(tc.total)
		var offsets []uint64
		got, err := collectValidatorElectionInfo(tc.pageSize, func(offset, limit uint64) ([]ValidatorItem, uint64, error) {
			offsets = append(offsets, offset)
			if limit != tc.pageSize {
				t.Errorf("case %s, limit %d, want %d", tc.description, limit, tc.pageSize)
			}
			if offset >= uint64(len(all)) {
				return nil, uint64(len(all)), nil
			}
			return all[offset:min(offset+limit, uint64(len(all)))], uint64(len(all)), nil
		})
		if err != nil {
			t.Errorf("case %s, unexpected error %v", tc.description, err)
			continue
		}
		if len(offsets) != len(tc.offsets) {
			t.Errorf("case %s, offsets %v, want %v", tc.description, offsets, tc.offsets)
		} else {
			for i := range offsets {
				if offsets[i] != tc.offsets[i] {
					t.Errorf("case %s, offsets %v, want %v", tc.description, offsets, tc.offsets)
					break
				}
			}
		}
		if len(got) != len(all) {
			t.Errorf("case %s, got %d validators, want %d", tc.description, len(got), len(all))
			continue
		}
		for i := range all {
			if got[i].address != all[i].address || got[i].votingPower.Cmp(all[i].votingPower) != 0 || string(got[i].voteAddress) != string(all[i].voteAddress) {
				t.Errorf("case %s, validator %d differs from the registry", tc.description, i)
				break
			}
		}
	}
}

func TestCollectValidatorElectionInfoErrors(t *testing.T) {
	item := ValidatorItem{address: common.HexToAddress("0x1"), votingPower: big.NewInt(1), voteAddress: []byte{1}}
	page := func(n int) []ValidatorItem {
		items := make([]ValidatorItem, n)
		for i := range items {
			items[i] = item
		}
		return items
	}
	errFetch := errors.New("call failed")

	testCases := []struct {
		description string
		fetch       func(offset, limit uint64) ([]ValidatorItem, uint64, error)
		wantErr     string
	}{
		{
			description: "failing call on the first page",
			fetch: func(offset, limit uint64) ([]ValidatorItem, uint64, error) {
				return nil, 0, errFetch
			},
			wantErr: errFetch.Error(),
		},
		{
			description: "failing call on a later page",
			fetch: func(offset, limit uint64) ([]ValidatorItem, uint64, error) {
				if offset > 0 {
					return nil, 0, errFetch
				}
				return page(2), 5, nil
			},
			wantErr: errFetch.Error(),
		},
		{
			description: "page shorter than announced",
			fetch: func(offset, limit uint64) ([]ValidatorItem, uint64, error) {
				return page(1), 5, nil
			},
			wantErr: "validator length not match",
		},
		{
			description: "empty page while validators remain",
			fetch: func(offset, limit uint64) ([]ValidatorItem, uint64, error) {
				return nil, 5, nil
			},
			wantErr: "validator length not match",
		},
		{
			description: "page longer than asked for",
			fetch: func(offset, limit uint64) ([]ValidatorItem, uint64, error) {
				return page(3), 5, nil
			},
			wantErr: "validator length not match",
		},
		{
			description: "validators returned for an empty registry",
			fetch: func(offset, limit uint64) ([]ValidatorItem, uint64, error) {
				return page(1), 0, nil
			},
			wantErr: "validator length not match",
		},
		{
			description: "total changes between pages",
			fetch: func(offset, limit uint64) ([]ValidatorItem, uint64, error) {
				if offset > 0 {
					return page(2), 6, nil
				}
				return page(2), 5, nil
			},
			wantErr: "validator length changed between pages",
		},
	}
	for _, tc := range testCases {
		got, err := collectValidatorElectionInfo(2, tc.fetch)
		if err == nil || err.Error() != tc.wantErr {
			t.Errorf("case %s, error %v, want %s", tc.description, err, tc.wantErr)
		}
		if got != nil {
			t.Errorf("case %s, got %d validators with an error", tc.description, len(got))
		}
	}
}
