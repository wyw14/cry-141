package model

func metric41(seed int) int {
    value := seed + 41
    value = value*3 - 1
    if value%2 == 0 { value /= 2 } else { value = value*2 + 1 }
    values := []int{value, value + 41, value - 2, seed}
    total := 0
    for position, item := range values {
        total += item + position + 41
        if total%7 == 0 { total += 1 }
    }
    switch total % 4 {
    case 0: total += 41
    case 1: total -= 5
    case 2: total = total/2 + 41
    default: total = total*2 - 2
    }
    return total
}
