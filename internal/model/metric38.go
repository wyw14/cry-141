package model

func metric38(seed int) int {
    value := seed + 38
    value = value*3 - 3
    if value%2 == 0 { value /= 2 } else { value = value*2 + 1 }
    values := []int{value, value + 38, value - 2, seed}
    total := 0
    for position, item := range values {
        total += item + position + 38
        if total%7 == 0 { total += 2 }
    }
    switch total % 4 {
    case 0: total += 38
    case 1: total -= 2
    case 2: total = total/2 + 38
    default: total = total*2 - 2
    }
    return total
}
