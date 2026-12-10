function analyzeBudget(prices, items, budget) {
    let affordableItems = []
    let totalBudgetNeeded = 0
    let itemsOutOfBudget = 0
    for (let i = 0; i < prices.length; i++) {
        if (prices[i] <= budget) {
            affordableItems.push(items[i])
            totalBudgetNeeded += prices[i]
        } else {
            itemsOutOfBudget++
        }
    }
    console.log(`Affordable items: ${affordableItems.join(",")}`)
    console.log(`Total budget needed: ${totalBudgetNeeded}`)
    console.log(`Items out of budget: ${itemsOutOfBudget}`)
}
