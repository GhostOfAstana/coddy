const purchaseList = []

const addItem = (item) => {
    purchaseList.push(item)
    console.log(`${item} added to the grocery list.`)
}

addItem("Milk")
addItem("Bread")
addItem("Eggs")

const removeItem = (item) => {
    let index = purchaseList.indexOf(item)
    if (index != -1) {
        purchaseList.splice(index, 1)
        console.log(`${item} removed from the grocery list.`)
    } else {
        console.log(`${item} is not in the grocery list.`)
    }
}

removeItem("Bread");
removeItem("Cheese");
