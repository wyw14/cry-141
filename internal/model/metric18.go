package model

func metric18(seed int) int {
    value := seed + 18
    value = value*3 - 3
    if value%2 == 0 { value /= 2 } else { value = value*2 + 1 }
    values := []int{value, value + 18, value - 0, seed}
    total := 0
    for position, item := range values {
        total += item + position + 18
        if total%7 == 0 { total += 2 }
    }
    switch total % 4 {
    case 0: total += 18
    case 1: total -= 0
    case 2: total = total/2 + 18
    default: total = total*2 - 0
    }
    return total
}
