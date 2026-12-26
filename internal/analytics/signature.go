package analytics

import (
	"cmp"
	"slices"
)

const (
	minSignatureCount = 5
	minSignatureShare = 70.0
	minSignatureRatio = 1.2
)

func calculateSignature(
	userFrequency, totalFrequency map[string]int,
	userWords, totalWords, limit int,
) []SignaturePhrase {
	if userWords == 0 || totalWords == 0 || limit <= 0 {
		return nil
	}

	userShare := Percentage(userWords, totalWords)

	var result []SignaturePhrase

	for value, count := range userFrequency {
		if count < minSignatureCount {
			continue
		}

		totalCount := totalFrequency[value]

		if totalCount == 0 {
			continue
		}

		share := Percentage(count, totalCount)
		ratio := share / userShare

		if share < minSignatureShare || ratio < minSignatureRatio {
			continue
		}

		result = append(result, SignaturePhrase{
			Value: value,
			Count: count,
			Total: totalCount,
			Share: share,
			Ratio: ratio,
		})
	}

	slices.SortFunc(result, func(a, b SignaturePhrase) int {
		if a.Count != b.Count {
			return cmp.Compare(b.Count, a.Count)
		}

		if a.Share != b.Share {
			return cmp.Compare(b.Share, a.Share)
		}

		return cmp.Compare(a.Value, b.Value)
	})

	if len(result) > limit {
		result = result[:limit]
	}

	return result
}

func SignaturePhrases(user, total TextStats, limit int) []SignaturePhrase {
	phrases := removeNestedPhrases(user.PhraseFrequency)

	return calculateSignature(
		phrases,
		total.PhraseFrequency,
		user.Words,
		total.Words,
		limit,
	)
}

func SignatureWords(user, total TextStats, limit int) []SignaturePhrase {
	words := FilterWords(user.WordFrequency)

	return calculateSignature(
		words,
		total.WordFrequency,
		user.Words,
		total.Words,
		limit,
	)
}
