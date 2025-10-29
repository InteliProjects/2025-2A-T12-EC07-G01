import React from "react";
import "./Input.css";

function Input({ label, type = "text", placeholder, value, onChange, required }) {
	return (
		<div className="input-group">
			<label className="input-label">{label}</label>
			<input
				type={type}
				placeholder={placeholder}
				className="input-field"
				value={value}
				onChange={onChange}
				required={required}
			/>
		</div>
	);
}

export default Input;
