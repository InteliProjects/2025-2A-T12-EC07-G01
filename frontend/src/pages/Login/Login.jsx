import { useState, useEffect } from "react";
import { useNavigate } from "react-router-dom";
import { useSignIn, useAuth } from '@clerk/clerk-react';
import Button from "../../components/Button/Button.jsx";
import Input from "../../components/Input/Input.jsx";
import { authService } from "../../services/auth.js";
import { apiClient } from "../../services/api.js";
import "./Login.css";
import logoImg from "../../assets/logo-login.png";
import pumpImg from "../../assets/image-login.png";
import tucanosBackground from "../../assets/tucanos-background.png";

function Login() {
	const [email, setEmail] = useState("");
	const [password, setPassword] = useState("");
	const [isLoading, setIsLoading] = useState(false);
	const [error, setError] = useState("");
	const navigate = useNavigate();
	const { signIn, setActive } = useSignIn();
	const { isSignedIn, isLoaded, signOut, getToken } = useAuth();

	useEffect(() => {
		if (isLoaded && isSignedIn) {
			navigate('/home');
		}
	}, [isLoaded, isSignedIn, navigate]);

	const handleSignOut = async () => {
		try {
			await signOut();
		} catch (error) {
			console.error('Sign out error:', error);
		}
	};

	const handleSubmit = async (e) => {
		e.preventDefault();
		setIsLoading(true);
		setError("");

		try {
			const result = await signIn.create({
				identifier: email,
				password: password,
			});

			if (result.status === 'complete') {
				await setActive({ session: result.createdSessionId });

				const token = await getToken();

				if (token) {
					authService.setToken(token);
				}

				try {
					await apiClient.put('/users/me/last-login');
				} catch (backendError) {
					console.warn('Failed to update lastLogin:', backendError);
				}

				navigate('/home');
			} else {
				throw new Error('Login incomplete');
			}
		} catch (error) {
			console.error('Login error:', error);
			setError(error.errors?.[0]?.message || error.message || 'Login failed. Please try again.');
		} finally {
			setIsLoading(false);
		}
	};

	if (!isLoaded) {
		return (
			<div className="login-container">
				<div className="login-card" style={{ backgroundImage: `url(${tucanosBackground})` }}>
					<div className="logo">
						<img src={logoImg} alt="Itucanos" className="logo-img" />
					</div>
					<h1 className="login-title">Carregando...</h1>
				</div>
				<div className="hero-image">
					<img src={pumpImg} alt="Bomba industrial verde" />
				</div>
			</div>
		);
	}

	if (isSignedIn) {
		return (
			<div className="login-container">
				<div className="login-card" style={{ backgroundImage: `url(${tucanosBackground})` }}>
					<div className="logo">
						<img src={logoImg} alt="Itucanos" className="logo-img" />
					</div>
					<h1 className="login-title">Você já está logado</h1>
					<p>Redirecionando para o início...</p>
					<Button onClick={handleSignOut} style={{ marginTop: '1rem' }}>
						Trocar de conta
					</Button>
				</div>
				<div className="hero-image">
					<img src={pumpImg} alt="Bomba industrial verde" />
				</div>
			</div>
		);
	}

	return (
		<div className="login-container">
			<div
				className="login-card"
				style={{ backgroundImage: `url(${tucanosBackground})` }}
			>
				<div className="logo">
					<img src={logoImg} alt="Itucanos" className="logo-img" />
				</div>

				<h1 className="login-title">Acesse a sua conta</h1>

				<form className="login-form" onSubmit={handleSubmit}>
					<Input
						label="Email"
						type="email"
						placeholder="Insira o seu email aqui"
						value={email}
						onChange={(e) => setEmail(e.target.value)}
						required
					/>

					<Input
						label="Senha"
						type="password"
						placeholder="Insira a sua senha aqui"
						value={password}
						onChange={(e) => setPassword(e.target.value)}
						required
					/>

					{error && <div className="error-message">{error}</div>}

					<Button type="submit" disabled={isLoading}>
						{isLoading ? "Entrando..." : "Entrar"}
					</Button>
				</form>
			</div>

			<div className="hero-image">
				<img src={pumpImg} alt="Bomba industrial verde" />
			</div>
		</div>
	);
}

export default Login;
