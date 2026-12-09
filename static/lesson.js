if (navigator.clipboard) {
    for (const button of document.querySelectorAll(".copy-code")) {
        const code = button.closest(".code-example").querySelector("code");
        button.hidden = false;
        button.addEventListener("click", async () => {
            try {
                await navigator.clipboard.writeText(code.textContent.trimEnd());
                button.textContent = "Скопировано";
            } catch {
                button.textContent = "Выдели код для копирования";
            }
        });
    }
}
