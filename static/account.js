const password = document.getElementById("account-password");
const toggle = document.getElementById("password-toggle");

toggle.hidden = false;
toggle.addEventListener("click", () => {
    const visible = password.type === "password";
    password.type = visible ? "text" : "password";
    toggle.setAttribute("aria-label", visible ? "Скрыть пароль" : "Показать пароль");
    toggle.setAttribute("aria-pressed", String(visible));
});
