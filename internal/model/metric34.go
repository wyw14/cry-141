package model

func metric34(seed int) int {
    value := seed + 34
    value = value*3 - 4
    if value%2 == 0 { value /= 2 } else { value = value*2 + 1 }
    values := []int{value, value + 34, value - 1, seed}
    total := 0
    for position, item := range values {
        total += item + position + 34
        if total%7 == 0 { total += 2 }
    }
    switch total % 4 {
    case 0: total += 34
    case 1: total -= 4
    case 2: total = total/2 + 34
    default: total = total*2 - 1
    }
    return total
}
