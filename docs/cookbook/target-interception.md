---
title: Target Interception
---

# Target Interception

A turret needs to hit a moving target. Aiming at the target's current position will miss, since the target will have moved by the time the projectile arrives. This page shows how to find the direction in which the turret should fire so that the projectile and the target meet.

![Turret intercepting a moving target](./target-interception-01.svg)

The known quantities are:

- $\vec{P_0}$ - the position of the target at the time of firing.
- $\vec{v_1}$ - the velocity of the target.
- $\vec{M}$ - the position from which the projectile is fired.
- $v_2$ - the speed of the projectile (a positive scalar).

The unknown quantities are:

- $t$ - the time it takes for the projectile to reach the target.
- $\vec{P_t}$ - the position at which the projectile hits the target.
- $\vec{d}$ - the direction in which to fire (a unit vector).

The target is assumed to move at a constant velocity and the projectile to travel in a straight line at a constant speed (i.e. no gravity or drag). The turret is assumed to already be facing $\vec{d}$ when it fires.

## Solution

Calculate the following coefficients.

$$
\vec{H} = \vec{P_0} - \vec{M}
$$

$$
\begin{aligned}
a &= \vec{v_1} \cdot \vec{v_1} - v_2^2 \\
b &= 2 (\vec{H} \cdot \vec{v_1}) \\
c &= \vec{H} \cdot \vec{H}
\end{aligned}
$$

The time to impact is then:

$$
t = \frac{2c}{-b + \sqrt{b^2 - 4ac}}
$$

And the direction in which to fire is:

$$
\vec{d} = \frac{\vec{H} + \vec{v_1} t}{v_2 t}
$$

The target cannot be hit if $b^2 - 4ac < 0$ or if the denominator of $t$ is not positive. This can only happen when the projectile is not faster than the target.

In code, this looks as follows:

```go
// InterceptDirection returns the direction in which a projectile needs to be
// fired in order to hit the target. It returns false if the target cannot be
// hit.
func InterceptDirection(
    targetPosition, targetVelocity dprec.Vec3,
    firePosition dprec.Vec3, projectileSpeed float64,
) (dprec.Vec3, bool) {
    h := dprec.Vec3Diff(targetPosition, firePosition)

    a := targetVelocity.SqrLength() - projectileSpeed*projectileSpeed
    b := 2.0 * dprec.Vec3Dot(h, targetVelocity)
    c := h.SqrLength()

    discriminant := b*b - 4.0*a*c
    if discriminant < 0.0 {
        return dprec.Vec3{}, false
    }
    denominator := -b + dprec.Sqrt(discriminant)
    if denominator <= 0.0 {
        return dprec.Vec3{}, false
    }
    t := 2.0 * c / denominator
    if t <= 0.0 {
        return dprec.Vec3{}, false // target is at the fire position
    }

    offset := dprec.Vec3Sum(h, dprec.Vec3Prod(targetVelocity, t))
    return dprec.UnitVec3(offset), true
}
```

**Note:** If the projectile inherits the velocity of the turret, use the velocity of the target relative to the turret for $\vec{v_1}$. The resulting $\vec{d}$ is then still the direction in which to fire, relative to the turret.

**Note:** When the two speeds are nearly equal, $t$ can become extremely large. In practice, projectiles have a limited lifetime, so it makes sense to also reject solutions where $t$ exceeds it.

## Derivation

### Equation for time

At time $t$ the target will have reached the following position.

$$
\vec{P_t} = \vec{P_0} + \vec{v_1} t
$$

The projectile needs to be at that same position at time $t$.

$$
\vec{P_t} = \vec{M} + \vec{d} v_2 t
$$

Combining the two gives us:

$$
\vec{P_0} + \vec{v_1} t = \vec{M} + \vec{d} v_2 t
$$

We move $\vec{M}$ to the left and substitute $\vec{H} = \vec{P_0} - \vec{M}$.

$$
\vec{H} + \vec{v_1} t = \vec{d} v_2 t
$$

This is a system of three equations, one for each axis.

$$
\begin{aligned}
H_x + v_{1x} t &= d_x v_2 t \\
H_y + v_{1y} t &= d_y v_2 t \\
H_z + v_{1z} t &= d_z v_2 t
\end{aligned}
$$

There are four unknowns: $d_x$, $d_y$, $d_z$ and $t$. The fourth equation that we need comes from $\vec{d}$ being a unit vector.

$$
d_x^2 + d_y^2 + d_z^2 = 1
$$

To make use of it, we square both sides of the three equations and add them together.

$$
(H_x + v_{1x} t)^2 + (H_y + v_{1y} t)^2 + (H_z + v_{1z} t)^2 = (d_x^2 + d_y^2 + d_z^2) v_2^2 t^2
$$

The term in the brackets on the right equals $1$, which eliminates $\vec{d}$.

$$
(H_x + v_{1x} t)^2 + (H_y + v_{1y} t)^2 + (H_z + v_{1z} t)^2 = v_2^2 t^2
$$

Next, we expand the squares and group by the powers of $t$.

$$
(H_x^2 + H_y^2 + H_z^2) + 2 (H_x v_{1x} + H_y v_{1y} + H_z v_{1z}) t + (v_{1x}^2 + v_{1y}^2 + v_{1z}^2) t^2 = v_2^2 t^2
$$

Each of the groups is a dot product.

$$
\vec{H} \cdot \vec{H} + 2 (\vec{H} \cdot \vec{v_1}) t + (\vec{v_1} \cdot \vec{v_1}) t^2 = v_2^2 t^2
$$

Moving everything to the left results in a quadratic equation for $t$.

$$
\underbrace{(\vec{v_1} \cdot \vec{v_1} - v_2^2)}_{a} t^2 + \underbrace{2 (\vec{H} \cdot \vec{v_1})}_{b} t + \underbrace{\vec{H} \cdot \vec{H}}_{c} = 0
$$

### Picking a root

The quadratic equation has the following solutions.

$$
t = \frac{-b \pm \sqrt{b^2 - 4ac}}{2a}
$$

We want the smallest positive one, i.e. the earliest hit that is in the future. Assuming that the target is not already at $\vec{M}$, we have $c > 0$ and there are three cases:

- **The projectile is faster** ($a < 0$). The roots have opposite signs, so there is always exactly one positive root. It is the one with the minus sign.
- **The projectile is slower** ($a > 0$). If there are real roots, they have the same sign. They are positive only when $b < 0$, meaning that the target is getting closer. The smaller one is the one with the minus sign.
- **The speeds are equal** ($a = 0$). The equation is linear and has the solution $t = -\frac{c}{b}$, which is positive only when $b < 0$.

In the first two cases we need the root with the minus sign.

$$
t = \frac{-b - \sqrt{b^2 - 4ac}}{2a}
$$

This form divides by zero when the speeds are equal. We can avoid that by multiplying both the numerator and the denominator by $-b + \sqrt{b^2 - 4ac}$.

$$
t = \frac{b^2 - (b^2 - 4ac)}{2a (-b + \sqrt{b^2 - 4ac})} = \frac{2c}{-b + \sqrt{b^2 - 4ac}}
$$

When $a = 0$ and $b < 0$, this evaluates to $-\frac{c}{b}$, so the one equation covers all three cases. Whenever there is no positive root, either the square root is not real or the denominator is not positive.

### Direction

With $t$ known, we get $\vec{d}$ from the combined equation above.

$$
\vec{d} = \frac{\vec{H} + \vec{v_1} t}{v_2 t}
$$

Since $\vec{d}$ is a unit vector, normalizing $\vec{H} + \vec{v_1} t$ produces the same result. The position of the hit, if needed, is $\vec{P_t} = \vec{P_0} + \vec{v_1} t$.
