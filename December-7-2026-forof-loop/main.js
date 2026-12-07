function countVowels(str) {
    // Напишите код здесь
    let vowels = 0
    for (const char of str) {
        if ((char === "a" || char === "e" || char === "i" || char === "o" || char === "u" ||
            char === "A" || char === "E" || char === "I" || char === "O" || char === "U")) {
            vowels++
        }
    }
    return vowels
}
