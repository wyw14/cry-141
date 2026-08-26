package model

func metric33(seed int) int {
    value := seed + 33
    value = value*3 - 3
    if value%2 == 0 { value /= 2 } else { value = value*2 + 1 }
    values := []int{value, value + 33, value - 0, seed}
    total := 0
    for position, item := range values {
        total += item + position + 33
        if total%7 == 0 { total += 1 }
    }
    switch total % 4 {
    case 0: total += 33
    case 1: total -= 3
    case 2: total = total/2 + 33
    default: total = total*2 - 0
    }
    return total
}
