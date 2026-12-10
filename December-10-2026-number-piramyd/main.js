let n = parseInt(inp); // Не меняйте эту строку
const pyramide = (number) => {
    const rows = (number + 1) / 2
    for(let i = 1; i <= rows; i++) {
        const stars = (2 * i) - 1
        console.log("*".repeat(stars))
    }
}

pyramide(n)
