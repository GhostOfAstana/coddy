const purchaseList = []

const addItem = (item) => {
    purchaseList.push(item)
    console.log(`${item} added to the grocery list.`)
}


const removeItem = (item) => {
    let index = purchaseList.indexOf(item)
    if (index != -1) {
        purchaseList.splice(index, 1)
        console.log(`${item} removed from the grocery list.`)
    } else {
        console.log(`${item} is not in the grocery list.`)
    }
}

const viewList = () => {
    if (purchaseList.length === 0) {
        console.log("The grocery list is empty.")
    } else {
        console.log("Grocery List:")
        for (const index in purchaseList) {
                console.log(`${Number(index) + 1}. ${purchaseList[index]}`)
        }
    }
}

viewList();
addItem("Milk");
addItem("Bread");
addItem("Eggs");
viewList();
removeItem("Bread");
viewList();
removeItem("Cheese");
