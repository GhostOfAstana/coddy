let text = inp;
// Напишите свой код ниже
const onlyp = (s) => {
    let charP = 0
    for (const char of s) {
        if (char.toLowerCase() === "p") {
            charP++
        }
    }
    return charP
}

console.log(onlyp(text))
