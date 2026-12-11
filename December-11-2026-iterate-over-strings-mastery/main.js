function reverseVowels(str) {
    const vowels = new Set(['a', 'e', 'i', 'o', 'u', 'A', 'E', 'I', 'O', 'U'])
    let massive = Array.from(str)
    let left = 0
    let right = massive.length - 1
    while (left < right) {
        while (left < right && !vowels.has(massive[left])) {
            left++
        }
        while (left < right && !vowels.has(massive[right])) {
            right--;
        }
        const temp = massive[left];
        massive[left] = massive[right];
        massive[right] = temp;
        left++
        right--
    }
    return massive.join("");
}
