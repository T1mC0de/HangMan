package cli

var hangmanStages = []string{
`
    
        
        
        
        |
        |
=========`,    
`
    
        |
        |
        |
        |
        |
=========`,
`
    +---+
        |
        |
        |
        |
        |
=========`,

`
    +---+
    |   |
        |
        |
        |
        |
=========`,

`
    +---+
    |   |
    0   |
        |
        |
        |
=========`,
`
    +---+
    |   |
    0   |
    |   |
        |
        |
=========`,
`
    +---+
    |   |
    0   |
    |\  |
        |
        |
=========`,
`
    +---+
    |   |
    0   |
   /|\  |
        |
        |
=========`,
`
    +---+
    |   |
    0   |
   /|\  |
    |   |
        |
=========`,
`
    +---+
    |   |
    0   |
   /|\  |
    |   |
   /    |
=========`,
`
    +---+
    |   |
    0   |
   /|\  |
    |   |
   / \  |
=========`,
}

func DrawHangman(attempt int) []string{
    switch attempt{
    case 1:
        return []string{hangmanStages[2], hangmanStages[10]}
    case 2:
        return []string{hangmanStages[0], hangmanStages[6], hangmanStages[10]}
    case 3:
        return []string{hangmanStages[0], hangmanStages[3], hangmanStages[6], hangmanStages[10]}
    case 4:
        return []string{hangmanStages[0], hangmanStages[2], hangmanStages[4], hangmanStages[7], hangmanStages[10]}
    case 5:
        return []string{hangmanStages[0], hangmanStages[1], hangmanStages[3], hangmanStages[5], hangmanStages[8], hangmanStages[10]}
    case 6:
        return []string{hangmanStages[0], hangmanStages[1], hangmanStages[3], hangmanStages[4], hangmanStages[6], hangmanStages[8], hangmanStages[10]}
    case 7:
        return []string{hangmanStages[0], hangmanStages[1], hangmanStages[2], hangmanStages[3], hangmanStages[4], hangmanStages[5], hangmanStages[7], hangmanStages[10]}
    case 8:
        return []string{hangmanStages[0], hangmanStages[1], hangmanStages[2], hangmanStages[3], hangmanStages[4], hangmanStages[5], hangmanStages[6], hangmanStages[8], hangmanStages[10]}
    case 9:
        return []string{hangmanStages[0], hangmanStages[1], hangmanStages[2], hangmanStages[3], hangmanStages[4], hangmanStages[5], hangmanStages[6], hangmanStages[7], hangmanStages[9], hangmanStages[10]}
    case 10:
        return hangmanStages
    default:
        return hangmanStages
    }
}

