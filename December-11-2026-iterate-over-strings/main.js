function countUniqueVowels(str) {
    const vowels = ['a', 'e', 'i', 'o', 'u', 'A', 'E', 'I', 'O', 'U'];
    // Напишите код здесь
    const uniqueVowels = new Set();
    for (let char of str) {
        if (vowels.includes(char)) {
            uniqueVowels.add(char)
        }
    }
    return uniqueVowels.size
}
// Не пишите ничего вне функции
