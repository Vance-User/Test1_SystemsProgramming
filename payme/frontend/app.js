const BASE_URL = "https://expert-space-waddle-r4wg65x75p553pg7r-4000.app.github.dev";

// ======================
// ADD BILL
// ======================
async function addBill() {
    const name = document.getElementById("name").value;
    const amount = parseFloat(document.getElementById("amount").value);

    console.log("Sending POST to:", `${BASE_URL}/bills`);

    const res = await fetch(`${BASE_URL}/bills`, {
        method: "POST",
        headers: {
            "Content-Type": "application/json"
        },
        body: JSON.stringify({ name, amount })
    });

    const errorBox = document.getElementById("error");
    errorBox.innerText = "";

    let data;
    try {
        data = await res.json();
    } catch {
        errorBox.innerText = "Server error or invalid response";
        return;
    }

    // Validation errors
    if (res.status === 422) {
        errorBox.innerText = Object.values(data).join(", ");
        return;
    }

    if (!res.ok) {
        errorBox.innerText = "Something went wrong";
        return;
    }

    loadBills();
}

// ======================
// LOAD BILLS
// ======================
async function loadBills() {
    console.log("Fetching from:", `${BASE_URL}/bills`);

    try {
        const res = await fetch(`${BASE_URL}/bills`);
        const data = await res.json();

        const list = document.getElementById("list");
        list.innerHTML = "";

        data.forEach(bill => {
            const li = document.createElement("li");

            li.innerHTML = `
                ${bill.name} - $${bill.amount}
                <button class="delete-btn" onclick="deleteBill(${bill.id})">Delete</button>
            `;

            list.appendChild(li);
        });

    } catch (err) {
        console.error("Error loading bills:", err);
    }
}

// ======================
// DELETE BILL
// ======================
async function deleteBill(id) {
    console.log("Deleting bill:", id);

    await fetch(`${BASE_URL}/bills?id=${id}`, {
        method: "DELETE"
    });

    loadBills();
}

// ======================
// INITIAL LOAD
// ======================
loadBills();