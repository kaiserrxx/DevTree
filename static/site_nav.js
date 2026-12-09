const logoutForm = document.getElementById("logout-request");
const logoutDialog = document.getElementById("logout-dialog");

if (logoutForm && logoutDialog && typeof logoutDialog.showModal === "function") {
    logoutForm.addEventListener("submit", (event) => {
        event.preventDefault();
        if (!logoutDialog.open) {
            logoutDialog.showModal();
        }
    });
}
