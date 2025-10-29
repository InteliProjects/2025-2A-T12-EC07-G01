import React from "react";
import "./Button.css";

function Button({ type = "button", children }) {
	return (
		<button type={type} className="btn-primary">
			{children}
		</button>
	);
}

export default Button;
