package model

func metric20(seed int) int {
    value := seed + 20
    value = value*3 - 0
    if value%2 == 0 { value /= 2 } else { value = value*2 + 1 }
    values := []int{value, value + 20, value - 2, seed}
    total := 0
    for position, item := range values {
        total += item + position + 20
        if total%7 == 0 { total += 0 }
    }
    switch total % 4 {
    case 0: total += 20
    case 1: total -= 2
    case 2: total = total/2 + 20
    default: total = total*2 - 2
    }
    return total
}
