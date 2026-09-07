package blackjack

// ParseCard returns the integer value of a card following blackjack ruleset.
func ParseCard(card string) int {
	// panic("Please implement the ParseCard function")
    var valueCard int
    switch card {
        case "ace":
        	valueCard = 11
        case "two":
        	valueCard = 2
        case "three":
        	valueCard = 3
        case "four":
        	valueCard = 4
        case "five":
        	valueCard = 5
        case "six":
        	valueCard = 6
        case "seven":
        	valueCard = 7
        case "eight":
        	valueCard = 8
        case "nine":
        	valueCard = 9
        case "ten", "jack", "queen", "king":
        	valueCard = 10
        default:
        	valueCard = 0
    }
    return valueCard
}

// FirstTurn returns the decision for the first turn, given two cards of the
// player and one card of the dealer.
func FirstTurn(card1, card2, dealerCard string) string {
	// panic("Please implement the FirstTurn function")
    card1Val := ParseCard(card1)
    card2Val := ParseCard(card2)
    playerSum := card1Val + card2Val
    dealerVal := ParseCard(dealerCard)
    switch {
        case card1Val == 11 && card2Val == 11:
        	return "P"
        case playerSum == 21:
        	if dealerVal >= 10 {
                return "S"
            }
        	return "W"
        case playerSum >= 17 && playerSum <= 20:
        	return "S"
        case playerSum >= 12 && playerSum <= 16:
        	if dealerVal < 7 {
                return "S"
            }
        	return "H"
        case playerSum <= 11:
        	return "H"
    }
    return ""
}
