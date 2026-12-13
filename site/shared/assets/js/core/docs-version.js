// The version picker is a <details> and works without this: closes it with Escape, and when the focus or a click goes
// elsewhere.
(function () {
  const picker = document.querySelector(".docs-version");
  if (!picker) return;
  const closeOutside = (event) => {
    if (picker.open && event.target instanceof Node && !picker.contains(event.target)) picker.open = false;
  };
  document.addEventListener("click", closeOutside);
  document.addEventListener("focusin", closeOutside);
  picker.addEventListener("keydown", (event) => {
    if (event.key !== "Escape" || !picker.open) return;
    picker.open = false;
    picker.querySelector("summary").focus();
  });
})();
