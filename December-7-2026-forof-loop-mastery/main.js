// Напишите код здесь
const countDigits = (str) => {
    let digits = 0
    for (const digit of str) {
        if (digit === "0" || digit === "1" || digit === "2" || digit === "3" || digit === "4" ||
            digit === "5" || digit === "6" || digit === "7" || digit === "8" || digit === "9") {
                digits++
            }
    }
    return digits
}
