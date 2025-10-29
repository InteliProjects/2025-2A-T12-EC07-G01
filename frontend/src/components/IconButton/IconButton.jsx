import React from "react";
import "./IconButton.css";
import expand from "../../assets/expand.svg";

/**
 * Botão de ícone pequeno para ações de card (ex.: expandir, abrir em tela cheia)
 * Props:
 * - ariaLabel: string (acessibilidade)
 * - onClick: () => void
 * - variant: "ghost" | "solid" (opcional, padrão ghost)
 * - className: string extra (opcional)
 */
export default function IconButton({
	ariaLabel,
	onClick,
	variant = "ghost",
	className = "",
}) {
	return (
		<button
			type="button"
			aria-label={ariaLabel}
			onClick={onClick}
			className={`icon-button ${variant} ${className}`}
		>
			<img src={expand} alt={ariaLabel || "Expandir"} />
		</button>
	);
}
