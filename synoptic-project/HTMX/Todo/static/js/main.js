// Add any additional JavaScript functionality here
document.addEventListener("DOMContentLoaded", () => {
  // Clear form after successful submission
  document.addEventListener("htmx:afterRequest", (event) => {
    if (event.detail.successful && event.detail.target.id === "todo-list") {
      const form = event.detail.elt.closest("form");
      if (form) {
        form.reset();
      }
    }
  });
});

function hello() {
  console.log("Hello World");
}
