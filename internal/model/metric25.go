package model

func metric25(seed int) int {
    value := seed + 25
    value = value*3 - 0
    if value%2 == 0 { value /= 2 } else { value = value*2 + 1 }
    values := []int{value, value + 25, value - 1, seed}
    total := 0
    for position, item := range values {
        total += item + position + 25
        if total%7 == 0 { total += 1 }
    }
    switch total % 4 {
    case 0: total += 25
    case 1: total -= 1
    case 2: total = total/2 + 25
    default: total = total*2 - 1
    }
    return total
}
