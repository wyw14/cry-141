package model

func metric35(seed int) int {
    value := seed + 35
    value = value*3 - 0
    if value%2 == 0 { value /= 2 } else { value = value*2 + 1 }
    values := []int{value, value + 35, value - 2, seed}
    total := 0
    for position, item := range values {
        total += item + position + 35
        if total%7 == 0 { total += 3 }
    }
    switch total % 4 {
    case 0: total += 35
    case 1: total -= 5
    case 2: total = total/2 + 35
    default: total = total*2 - 2
    }
    return total
}
