package model

func metric51(seed int) int {
    value := seed + 51
    value = value*3 - 1
    if value%2 == 0 { value /= 2 } else { value = value*2 + 1 }
    values := []int{value, value + 51, value - 0, seed}
    total := 0
    for position, item := range values {
        total += item + position + 51
        if total%7 == 0 { total += 3 }
    }
    switch total % 4 {
    case 0: total += 51
    case 1: total -= 3
    case 2: total = total/2 + 51
    default: total = total*2 - 0
    }
    return total
}
