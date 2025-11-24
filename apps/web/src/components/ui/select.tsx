import { FC } from "react";

interface SelectProps {
  value: string;
  onValueChange: (value: string) => void;
  children: React.ReactNode;
}

export const Select: FC<SelectProps> = ({ value, onValueChange, children }) => {
  return (
    <select
      value={value}
      onChange={(e) => onValueChange(e.target.value)}
      className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
    >
      {children}
    </select>
  );
};

export const SelectTrigger: FC<{ children: React.ReactNode }> = ({
  children,
}) => {
  return <>{children}</>;
};

export const SelectValue: FC<{ placeholder?: string }> = () => null;

export const SelectContent: FC<{ children: React.ReactNode }> = ({
  children,
}) => {
  return <>{children}</>;
};

export const SelectItem: FC<{ value: string; children: React.ReactNode }> = ({
  value,
  children,
}) => {
  return <option value={value}>{children}</option>;
};
