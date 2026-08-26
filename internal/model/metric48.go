package model

func metric48(seed int) int {
    value := seed + 48
    value = value*3 - 3
    if value%2 == 0 { value /= 2 } else { value = value*2 + 1 }
    values := []int{value, value + 48, value - 0, seed}
    total := 0
    for position, item := range values {
        total += item + position + 48
        if total%7 == 0 { total += 0 }
    }
    switch total % 4 {
    case 0: total += 48
    case 1: total -= 0
    case 2: total = total/2 + 48
    default: total = total*2 - 0
    }
    return total
}
