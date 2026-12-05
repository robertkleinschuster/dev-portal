#import "PTEmptyView.h"
#import "PTActionButton.h"
#import "PTTheme.h"

@implementation PTEmptyView {
    UIImageView *_symbol;
    UILabel *_title, *_text;
    PTActionButton *_button;
    UIActivityIndicatorView *_spinner;
}

- (instancetype)initWithFrame:(CGRect)frame {
    if ((self = [super initWithFrame:frame])) {
        _symbol = [UIImageView new];
        _symbol.preferredSymbolConfiguration = [UIImageSymbolConfiguration configurationWithPointSize:44 weight:UIImageSymbolWeightLight];
        _symbol.tintColor = UIColor.tertiaryLabelColor;
        _spinner = [[UIActivityIndicatorView alloc] initWithActivityIndicatorStyle:UIActivityIndicatorViewStyleLarge];
        _spinner.hidesWhenStopped = YES;
        _title = [PTTheme label:UIFontTextStyleTitle3 weight:UIFontWeightSemibold color:UIColor.labelColor];
        _text = [PTTheme label:UIFontTextStyleBody weight:UIFontWeightRegular color:UIColor.secondaryLabelColor];
        _title.textAlignment = _text.textAlignment = NSTextAlignmentCenter;
        _button = [PTActionButton buttonLarge:YES];
        [_button addTarget:self action:@selector(tapped) forControlEvents:UIControlEventTouchUpInside];
        UIStackView *col = [[UIStackView alloc] initWithArrangedSubviews:@[_spinner, _symbol, _title, _text, _button]];
        col.axis = UILayoutConstraintAxisVertical;
        col.alignment = UIStackViewAlignmentCenter;
        col.spacing = 10;
        [col setCustomSpacing:18 afterView:_text];
        col.translatesAutoresizingMaskIntoConstraints = NO;
        [self addSubview:col];
        [NSLayoutConstraint activateConstraints:@[
            [col.centerXAnchor constraintEqualToAnchor:self.centerXAnchor],
            [col.centerYAnchor constraintEqualToAnchor:self.safeAreaLayoutGuide.centerYAnchor constant:-30],
            [col.widthAnchor constraintLessThanOrEqualToConstant:420],
            [col.leadingAnchor constraintGreaterThanOrEqualToAnchor:self.layoutMarginsGuide.leadingAnchor constant:16],
            [col.trailingAnchor constraintLessThanOrEqualToAnchor:self.layoutMarginsGuide.trailingAnchor constant:-16],
        ]];
    }
    return self;
}

- (void)showSymbol:(NSString *)symbol title:(NSString *)title text:(NSString *)text button:(NSString *)button busy:(BOOL)busy {
    _symbol.image = [UIImage systemImageNamed:symbol];
    _symbol.hidden = busy;
    if (busy) [_spinner startAnimating]; else [_spinner stopAnimating];
    _title.text = title;
    _text.text = text;
    _text.hidden = !text.length;
    _button.hidden = !button;
    if (button) [_button showTitle:button prominent:YES];
}

- (void)tapped { if (_onButton) _onButton(); }

@end
