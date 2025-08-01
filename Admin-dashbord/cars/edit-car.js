// edit-car.js
document.addEventListener("DOMContentLoaded", async () => {
const token = localStorage.getItem("adminToken");
  const params = new URLSearchParams(window.location.search);
  const carId = params.get("id");

  if (!carId) {
    alert("Car ID not found");
    return;
  }

  // Get elements
  const form = document.getElementById("editCarForm");
  const name = document.getElementById("name");
  const brand = document.getElementById("brand");
  const fuel_type = document.getElementById("fuel_type");
  const description = document.getElementById("description");
  const image = document.getElementById("image");

  // Fetch existing car details
  try {
    const res = await fetch(`http://localhost:8080/admin/car/${carId}`, {
      headers: {
        Authorization: `Bearer ${token}`,
      },
    });
    if (!res.ok) throw new Error("Car not found");
    const car = await res.json();

    name.value = car.name;
    brand.value = car.brand;
    fuel_type.value = car.fuel_type;
    description.value = car.description;
    image.value = car.image;
  } catch (err) {
    alert("Failed to load car details.");
    console.error(err);
  }

  // Update car on submit
  form.addEventListener("submit", async (e) => {
    e.preventDefault();

    const updatedCar = {
      name: name.value,
      brand: brand.value,
      fuel_type: fuel_type.value,
      description: description.value,
      image: image.value,
    };

    try {
      const res = await fetch(`http://localhost:8080/admin/car/${carId}`, {
        method: "PUT",
        headers: {
          "Content-Type": "application/json",
          Authorization: `Bearer ${token}`,
        },
        body: JSON.stringify(updatedCar),
      });

      if (!res.ok) throw new Error("Update failed");

      alert("Car updated successfully!");
      window.location.href = "cars.html";
    } catch (err) {
      alert("Failed to update car.");
      console.error(err);
    }
  });
});
