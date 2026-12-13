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

const helpButton = document.getElementById("show-help");
const helpDialog = document.getElementById("help-dialog");

if (helpButton && helpDialog) {
    // Кнопка в старой версии страницы скрыта до загрузки скрипта.
    helpButton.hidden = false;
    if (!helpButton.hasAttribute("commandfor") || !("commandForElement" in helpButton)) {
        helpButton.addEventListener("click", () => helpDialog.showModal());
    }
}
