let n = parseInt(inp); // Не меняйте эту строку

// Напишите свой код ниже
let isSet = (n) => {
    for (let i = 1; i <= n; i++) {
        for (let j = 1; j <= n; j++) {
            if (i * j === n) {
                console.log(i, j)
            }
        }
    }
}

isSet(n)
