import { type InertiaLinkProps, Link } from '@inertiajs/react';
import type { AnchorHTMLAttributes, ReactNode } from 'react';
import { type ButtonSize, type ButtonVariant, buttonClass } from './classes';

interface StyleProps {
    variant?: ButtonVariant;
    size?: ButtonSize;
    /** Usually an `<Icon />`. */
    leadingIcon?: ReactNode;
    className?: string;
    children: ReactNode;
}

/** Internal navigation through Inertia; `method`, `as`, `data`, and `preserveScroll` are passed to `Link`. */
type InertiaLinkButtonProps = StyleProps &
    Omit<InertiaLinkProps, 'className' | 'children' | 'size'> & {
        href: string;
        external?: false;
    };

/** A plain `<a>` for responses Inertia must not handle, such as CSV downloads. */
type ExternalLinkButtonProps = StyleProps &
    Omit<AnchorHTMLAttributes<HTMLAnchorElement>, 'className' | 'children' | 'size'> & {
        href: string;
        external: true;
    };

export type LinkButtonProps = InertiaLinkButtonProps | ExternalLinkButtonProps;

export default function LinkButton(props: LinkButtonProps) {
    if (props.external) {
        const { external: _external, variant, size, leadingIcon, className, children, ...anchor } = props;
        return (
            <a className={buttonClass(variant, size, className)} {...anchor}>
                {leadingIcon}
                {children}
            </a>
        );
    }

    const { external: _external, variant, size, leadingIcon, className, children, ...link } = props;
    return (
        <Link className={buttonClass(variant, size, className)} {...link}>
            {leadingIcon}
            {children}
        </Link>
    );
}
