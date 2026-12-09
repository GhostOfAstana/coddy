const purchaseList = []

const addItem = (item) => {
    purchaseList.push(item)
    console.log(`${item} added to the grocery list.`)
}

addItem("Milk")
addItem("Bread")
addItem("Eggs")
